# Acadock Monitoring - Docker container monitoring v2.1.1

This webservice provides live data on Docker containers. It takes
data from the Linux kernel control groups and from the namespace of
the container and expose them through a HTTP API.

> This software is currently used in production.

## Configuration

From environment

* `PORT`: port to bind (4244 by default)
* `DOCKER_URL`: docker endpoint (http://127.0.0.1:4243 by default)
* `REFRESH_TIME`: number of second between CPU/net refresh (1 by default)
* `CGROUP_DIR`: mountpoint of cgroups (default to /sys/fs/cgroup)
* `CGROUP_SOURCE`: "docker" or "systemd" (docker by default)
  docker:  /sys/fs/cgroup/:cgroup/memory/docker
  systemd: /sys/fs/cgroup/:cgroup/memory/system.slice/docker-#{id}.slice
* `PROC_DIR`: procfs mountpoint (default to /proc)
* `PROC_MOUNTINFO_PID`: PID used to read mountinfo for IO device mountpoints (default to the acadock-monitoring PID). Set it to 1 with `PROC_DIR=/host/proc` to use the host/root mount namespace from a container.
* `CONTAINER_INTERFACE_NAME` sets the interface to monitor inside each Docker container (defaults to `eth0`). Chef deployments set it through the `node["acadock"]["container_interface_name"]` attribute.
* `DEBUG`: output of debugging information (default "false", switch to "true" to enable)
* `HTTP_USERNAME`: required; the service panics if it is empty
* `HTTP_PASSWORD`: primary HTTP basic authentication password
* `HTTP_PASSWORDS`: required comma-separated passwords for the configured `HTTP_USERNAME`; the service panics if it is empty

## Docker

Run from docker:

```bash
docker run -v /sys/fs/cgroup:/host/cgroup:ro         -e CGROUP_DIR=/host/cgroup \
           -v /proc:/host/proc:ro -e PROC_DIR=/host/proc -e PROC_MOUNTINFO_PID=1 \
           -v /var/run/docker.sock:/host/docker.sock -e DOCKER_URL=unix:///host/docker.sock \
           -p 4244:4244 --privileged --pid=host --network=host \
           -d scalingo/acadock-monitoring
```

- `--pid=host`: The daemon has to find the real /proc/#{pid}/ns directory to enter a namespace
- `--network=host`: Acadock should in the host namespace to access other containers network namespaces (for network metrics)
- `--privileged`: Acadock has to enter the other containers namespaces

## API

* Memory consumption

    `GET /containers/:id/mem`

    Return 200 OK
    Content-Type: application/json

```json
{
  "mem_usage": 123,
  "mem_limit": 5000,
  "max_mem_usage": 500,
  "max_swap_mem_usage": 200,
  "swap_mem_usage": 145,
  "swap_mem_limit": 1000
}
```

* CPU usage (percentage)

    Return 200 OK
    Content-Type: text/plain
    `GET /containers/:id/cpu`

* Network usage (bytes and percentage)

    Return 200 OK
    Content-Type: application/json
    `GET /containers/:id/net`

* Mem+CPU+Network for a container

    Return 200 OK
    Content-Type: application/json
    `GET /containers/:id/usage`

* Mem+CPU+Network for **all** containers

    Return 200 OK
    Content-Type: application/json
    `GET /containers/usage`

## Release a New Version

Bump new version number in:

- `CHANGELOG.md`
- `README.md`

Commit, tag and create a new release:

```sh
version="2.1.1"

git switch --create release/${version}
git add CHANGELOG.md README.md
git commit --message="Bump v${version}"
git push --set-upstream origin release/${version}
gh pr create --reviewer=Scalingo/team-ist --fill-first
```

Once the pull request merged, you can tag the new release.

```sh
git tag v${version}
git push origin master v${version}
gh release create v${version} --generate-notes --prerelease
gh release view v${version} --web
```

Build locally the archives. You can use the following command, it will automatically use the version of the last tag created.

```sh
goreleaser release --skip=publish,announce,sign --clean
```

On the web interface, unset the pre-release checkbox, check the "Set as the latest release" checkbox, and upload the archives in the `dist` folder.

Last, for this release to be used in the staging environment, the version must also be updated in the [kitchen]([https://github.com/Scalingo/appsdeck-kitchen/blob/79304a3e201bc67f9ce03f9e5550c464dba14709/scalingo-cookbooks/scalingo/attributes/default.rb#L90-L94](https://github.com/Scalingo/appsdeck-kitchen/blob/e73e141d8f5a6f330ad30e5a854313f404dcfd95/scalingo-cookbooks/acadock/attributes/default.rb#L1)). The version used in the production environment is declared in the [`production.rb` file]([https://github.com/Scalingo/appsdeck-kitchen/blob/79304a3e201bc67f9ce03f9e5550c464dba14709/environments/production.rb#L115-L117](https://github.com/Scalingo/appsdeck-kitchen/blob/e73e141d8f5a6f330ad30e5a854313f404dcfd95/environments/production.rb#L197-L199)).
