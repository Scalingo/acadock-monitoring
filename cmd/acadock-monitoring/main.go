package main

import (
	"context"
	"flag"
	"net/http"
	"net/http/pprof"
	"os"
	"slices"
	"strconv"

	"github.com/gorilla/mux"
	"github.com/urfave/negroni/v3"

	"github.com/Scalingo/acadock-monitoring/v2/cgroup"
	"github.com/Scalingo/acadock-monitoring/v2/config"
	"github.com/Scalingo/acadock-monitoring/v2/cpu"
	"github.com/Scalingo/acadock-monitoring/v2/docker"
	"github.com/Scalingo/acadock-monitoring/v2/filters"
	"github.com/Scalingo/acadock-monitoring/v2/net"
	"github.com/Scalingo/acadock-monitoring/v2/procfs"
	"github.com/Scalingo/acadock-monitoring/v2/resources"
	"github.com/Scalingo/acadock-monitoring/v2/webserver"
	"github.com/Scalingo/go-handlers"
	"github.com/Scalingo/go-utils/graceful"
	"github.com/Scalingo/go-utils/logger"
)

type JSONContentTypeMiddleware struct{}

func (m *JSONContentTypeMiddleware) ServeHTTP(res http.ResponseWriter, req *http.Request, next http.HandlerFunc) {
	res.Header().Set("Content-Type", "application/json")
	next(res, req)
}

func main() {
	if config.Debug {
		os.Setenv("LOGGER_LEVEL", "debug")
	}

	log := logger.Default()
	ctx := logger.ToCtx(context.Background(), log)

	doProfile := flag.Bool("profile", false, "profile app")
	flag.Parse()

	hostCPU := procfs.NewCPUStatReader(ctx)
	hostMemory := procfs.NewMemInfoReader(ctx)
	hostLoadAvg := procfs.NewLoadAvgReader(ctx)
	queueLength, err := filters.NewExponentialSmoothing(procfs.FilterWrap(hostLoadAvg),
		filters.WithQueueLength(config.QueueLengthElementsNeeded),
		filters.WithAverageConfig(config.QueueLengthPointsPerSample, config.QueueLengthSamplingInterval),
	)
	if err != nil {
		log.Fatalln(err)
	}
	go queueLength.Start(ctx)

	containerRepository := docker.NewContainerRepository()
	mountInfoPID := 0
	if config.ENV["PROC_MOUNTINFO_PID"] != "" {
		mountInfoPID, err = strconv.Atoi(config.ENV["PROC_MOUNTINFO_PID"])
		if err != nil {
			log.Fatalln(err)
		}
	}
	mountInfos, err := procfs.NewMountInfoReader(ctx, config.ENV["PROC_DIR"], mountInfoPID)
	if err != nil {
		log.Fatalln(err)
	}
	go mountInfos.Start(ctx)
	cgroupStatsReader := cgroup.NewStatsReader(mountInfos)
	go containerRepository.StartListeningToNewContainers(ctx)
	cpuMonitor := cpu.NewCPUUsageMonitor(containerRepository, hostCPU, cgroupStatsReader)
	go cpuMonitor.Start(ctx)
	netMonitor := net.NewNetMonitor(ctx, containerRepository)
	go netMonitor.Start()
	resourcesGetter := resources.NewUsageGetter(cgroupStatsReader)

	controller := webserver.NewController(resourcesGetter, cpuMonitor, netMonitor, queueLength, hostMemory)

	globalRouter := mux.NewRouter()
	r := handlers.NewRouter(log)
	r.Use(handlers.AuthMiddleware(func(user, password string) bool {
		if user != config.ENV["HTTP_USERNAME"] {
			return false
		}
		if password == config.ENV["HTTP_PASSWORD"] && config.ENV["HTTP_PASSWORD"] != "" {
			return true
		}
		return slices.Contains(config.HTTPPasswords, password)
	}))
	r.Use(handlers.ErrorMiddleware)

	r.HandleFunc("/containers/{id}/mem", controller.ContainerMemUsageHandler).Methods("GET")
	r.HandleFunc("/containers/{id}/io", controller.ContainerIOUsageHandler).Methods("GET")
	r.HandleFunc("/containers/{id}/cpu", controller.ContainerCPUUsageHandler).Methods("GET")
	r.HandleFunc("/containers/{id}/net", controller.ContainerNetUsageHandler).Methods("GET")
	r.HandleFunc("/containers/{id}/usage", controller.ContainerUsageHandler).Methods("GET")
	r.HandleFunc("/containers/usage", controller.ContainersUsageHandler).Methods("GET")
	r.HandleFunc("/host/usage", controller.HostResourcesHandler).Methods("GET")

	if *doProfile {
		pprofRouter := mux.NewRouter()
		log.Info("Enable profiling")
		pprofRouter.HandleFunc("/debug/pprof", pprof.Index).Methods("GET")
		pprofRouter.HandleFunc("/debug/pprof/cmdline", pprof.Cmdline).Methods("GET")
		pprofRouter.HandleFunc("/debug/pprof/profile", pprof.Profile).Methods("GET")
		pprofRouter.HandleFunc("/debug/pprof/symbol", pprof.Symbol).Methods("GET")
		pprofRouter.HandleFunc("/debug/pprof/symbol", pprof.Symbol).Methods("POST")
		pprofRouter.Handle("/debug/pprof/block", pprof.Handler("block")).Methods("GET")
		pprofRouter.Handle("/debug/pprof/heap", pprof.Handler("heap")).Methods("GET")
		pprofRouter.Handle("/debug/pprof/goroutine", pprof.Handler("goroutine")).Methods("GET")
		pprofRouter.Handle("/debug/pprof/threadcreate", pprof.Handler("threadcreate")).Methods("GET")

		globalRouter.Handle("/debug/pprof/{prop:.*}", pprofRouter)
	}

	r.HandleFunc("/{any:.*}", func(res http.ResponseWriter, req *http.Request, params map[string]string) error {
		res.WriteHeader(404)
		_, _ = res.Write([]byte(`{"error": "not found"}`))
		return nil
	})

	globalRouter.Handle("/{any:.+}", r)

	n := negroni.New(negroni.NewRecovery(), &JSONContentTypeMiddleware{})
	n.UseHandler(globalRouter)

	s := graceful.NewService()

	err = s.ListenAndServe(ctx, "tcp", ":"+config.ENV["PORT"], n)
	if err != nil {
		log.WithError(err).Error("Fail to stop http server")
	}
}
