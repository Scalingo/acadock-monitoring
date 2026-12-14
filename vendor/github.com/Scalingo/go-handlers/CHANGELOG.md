# Changelog

## To be Released

## v1.11.2

- fix(auth_middleware): return 401 instead of panicking on a malformed `Authorization` header
- chore(deps): bump several dependencies

## v1.11.1

- chore(deps): bump several dependencies

## v1.11.0

- feat(otel) Improve opentelemetry instrumentation by integrating with gorilla mux, add missing http.route attribute

## v1.10.0

- deprecation(constructor) Add deprecation command for `New()` method
- feat(otel) Add opentelemetry instrumentation by default for all requests served by the server

## v1.9.2

- fix(profiling_router): correctly initialize the empty router
- chore(deps): various dependencies updates

## v1.9.1

- build(go.mod): update github.com/Scalingo/go-utils/errors from v3.0.0 to v3.1.1

## v1.9.0

- build(go.mod): update go to 1.24
- build(go.mod): update github.com/Scalingo/go-utils/logger to 1.6.0
- build(go.mod): update github.com/urfave/negroni from v1 to v3
- build(go.mod): update github.com/Scalingo/go-utils/errors from v2 to v3
- feature(error_middleware): use JSON if the client accepts it

## v1.8.2

- feat(middleware): add a middleware to set the `Content-Type` to `application/json`

## v1.8.1

- feat(errors): add bad request errors

## v1.8.0

- feat(middleware): add a middleware to reject HTTP request
- feat(middleware): Add secure headers middleware

## v1.7.0

- feat(router): add profiling router using pprof

## v1.6.0

- chore(deps): bump github.com/gofrs/uuid from 4.3.0+incompatible to 4.3.1+incompatible
- feat(error_middleware): use RootCtxOrFallback to retrieve ctx and get its logger

## v1.5.0

- feat(error_middleware): return 401 for invalid token errors
- chore(deps): bump github.com/stretchr/testify from 1.8.0 to 1.8.1

## v1.4.5

- feat(error_middleware): log at info level for all non-5xx errors
- chore(deps): bump github.com/gofrs/uuid from 4.2.0+incompatible to 4.3.0+incompatible
- chore(deps): bump github.com/Scalingo/go-utils/logger
- chore(deps): bump github.com/sirupsen/logrus from 1.8.1 to 1.9.0

## v1.4.4

- chore(go): use go 1.17
- Bump github.com/stretchr/testify from 1.7.0 to 1.7.1

## v1.4.3

- feat(error_middleware): log and error for all 5xx status code

## v1.4.2

- fix(error_middleware): better detection of JSON Content-Type
- fix(error_middleware): do not write a body if it has already been written
- Bump github.com/gofrs/uuid from 4.1.0+incompatible to 4.2.0+incompatible

## v1.4.1

- Bump github.com/sirupsen/logrus from 1.7.0 to 1.8.1
- fix(error_middleware): ValidationError shouldn't be logged as Error
- Bump github.com/Scalingo/go-utils/logger from 1.0.0 to 1.1.0
- chore(deps): upgrade github.com/gofrs/uuid from 3.4.0 to 4.1.0

## v1.4.0

- Don't return an invalid auth error for AuthMiddleware and add the ability to encode the error in json instead of text
  [#27](https://github.com/Scalingo/go-handlers/pull/27)

## v1.3.1

- Bump github.com/stretchr/testify from 1.5.1 to 1.7.0 #24
- Bump github.com/gorilla/mux from 1.7.4 to 1.8.0 #25
- Bump github.com/gofrs/uuid from 3.2.0+incompatible to 3.4.0+incompatible #26

## v1.3.0 - 14 Apr 2019

- Update all dependencies
- Use github.com/gofrs/uuid instead of unsecure github.com/satori/go.uuid

## v1.2.6 - 5 Jul 2019

- Change UUID generation lib

## v1.2.5 - 12 Apr 2019

- Error middleware handle the case of ValidationErrors

## v1.2.4 - 9 Jan 2018

- Accept github.com/Scalingo/go-utils.ErrCtx to pass ctx to error middleware

## v1.2.3 - 29 Nov 2017

- Add ability to create logging level filters in the LoggerMiddleware
- Possibility to create a router without any logging middleware

## v1.2.1 - v1.2.2

- Accept a logrus.FieldLogger instead of a \*logrus.Logger when creating a router

## v1.2.0

- First tagged version
