## [1.13.5](https://github.com/amplitude/experiment-go-server/compare/v1.13.4...v1.13.5) (2026-12-10)


### Bug Fixes

* **evaluation:** align local rule operators with shared engine ([#58](https://github.com/amplitude/experiment-go-server/issues/58)) ([58793f8](https://github.com/amplitude/experiment-go-server/commit/58793f827906687cadbec30a722c4cc66df1e226))
* **experiment:** preserve caller users and track assignment groups ([#59](https://github.com/amplitude/experiment-go-server/issues/59)) ([8bb707b](https://github.com/amplitude/experiment-go-server/commit/8bb707b4e95dd3807288c0a75e0b452604893c80))
* **local:** preserve flags and retry cohorts on HTTP errors ([#57](https://github.com/amplitude/experiment-go-server/issues/57)) ([58b69f4](https://github.com/amplitude/experiment-go-server/commit/58b69f4d4509bb0a19df5383a4349acce8a5b743))

## [1.13.4](https://github.com/amplitude/experiment-go-server/compare/v1.13.3...v1.13.4) (2026-12-09)


### Bug Fixes

* **local:** retain all cohort condition IDs ([#56](https://github.com/amplitude/experiment-go-server/issues/56)) ([8f37082](https://github.com/amplitude/experiment-go-server/commit/8f370825ef7bcdf5309da2e9de407dcebc5482fd))

## [1.13.3](https://github.com/amplitude/experiment-go-server/compare/v1.13.2...v1.13.3) (2026-12-01)


### Bug Fixes

* **remote:** respect cancellation, retry eligibility, and Retry-After in fetch retries ([#54](https://github.com/amplitude/experiment-go-server/issues/54)) ([14fcbda](https://github.com/amplitude/experiment-go-server/commit/14fcbda5cb794fc8e8680485dd2cf18201401402))

## [1.13.2](https://github.com/amplitude/experiment-go-server/compare/v1.13.1...v1.13.2) (2026-11-30)


### Performance Improvements

* **local:** binary search cohort membership instead of linear scan ([#52](https://github.com/amplitude/experiment-go-server/issues/52)) ([147d144](https://github.com/amplitude/experiment-go-server/commit/147d144f409d0263f8ca99cb85a53939f7c6d9e2))
* **local:** only look up cohorts targeted by the flags being evaluated ([#53](https://github.com/amplitude/experiment-go-server/issues/53)) ([f21a02c](https://github.com/amplitude/experiment-go-server/commit/f21a02c5e29d3d637f885d7c12052c7cd0d11add))

## [1.13.1](https://github.com/amplitude/experiment-go-server/compare/v1.13.0...v1.13.1) (2026-09-10)


### Bug Fixes

* **remote:** default LoggerProvider when a config is supplied ([#51](https://github.com/amplitude/experiment-go-server/issues/51)) ([5dd8e06](https://github.com/amplitude/experiment-go-server/commit/5dd8e06855399491e5457dad87b1d96065dfcdb0))

# [1.13.0](https://github.com/amplitude/experiment-go-server/compare/v1.12.0...v1.13.0) (2026-08-12)


### Features

* **remote:** add FlagKeys option to fetch requests ([#50](https://github.com/amplitude/experiment-go-server/issues/50)) ([c5b8161](https://github.com/amplitude/experiment-go-server/commit/c5b81616d932c17dd94304dacf786ae6e37bcdc6))

# [1.12.0](https://github.com/amplitude/experiment-go-server/compare/v1.11.2...v1.12.0) (2026-07-09)


### Features

* **local:** require Go 1.22 for tmaxmax/go-sse and cover the SSE adapter ([#49](https://github.com/amplitude/experiment-go-server/issues/49)) ([dd61724](https://github.com/amplitude/experiment-go-server/commit/dd61724291a11eeb303508ccde54d21726f0fff5)), closes [#48](https://github.com/amplitude/experiment-go-server/issues/48)

## [1.11.2](https://github.com/amplitude/experiment-go-server/compare/v1.11.1...v1.11.2) (2026-06-30)


### Bug Fixes

* use server url for base path ([#47](https://github.com/amplitude/experiment-go-server/issues/47)) ([2089cb3](https://github.com/amplitude/experiment-go-server/commit/2089cb3e4fb88221144b7834c71b69886ed1adf5))

## [1.11.1](https://github.com/amplitude/experiment-go-server/compare/v1.11.0...v1.11.1) (2026-05-08)


### Bug Fixes

* include experiment key on local-eval exposure events ([#46](https://github.com/amplitude/experiment-go-server/issues/46)) ([dc85e36](https://github.com/amplitude/experiment-go-server/commit/dc85e36a76293a538e59b29aea2adf1f43041639)), closes [amplitude/experiment-node-server#83](https://github.com/amplitude/experiment-node-server/issues/83)

# [1.11.0](https://github.com/amplitude/experiment-go-server/compare/v1.10.1...v1.11.0) (2026-04-28)


### Features

* support multi-value array properties for non-set operators ([#45](https://github.com/amplitude/experiment-go-server/issues/45)) ([da41c28](https://github.com/amplitude/experiment-go-server/commit/da41c282e77d0125b98386442174244d790b2709))

## [1.10.1](https://github.com/amplitude/experiment-go-server/compare/v1.10.0...v1.10.1) (2026-03-06)


### Bug Fixes

* goroutine leak ([#41](https://github.com/amplitude/experiment-go-server/issues/41)) ([c8912ff](https://github.com/amplitude/experiment-go-server/commit/c8912ff9b7d3a0b43c298c036ceb603078239267))

# [1.10.0](https://github.com/amplitude/experiment-go-server/compare/v1.9.0...v1.10.0) (2026-01-07)


### Features

* add assignment exposure tracking option ([#39](https://github.com/amplitude/experiment-go-server/issues/39)) ([97ca314](https://github.com/amplitude/experiment-go-server/commit/97ca3147febdf92b174a652f79917838f2f1547b))
* add exposure service ([#40](https://github.com/amplitude/experiment-go-server/issues/40)) ([466f8ce](https://github.com/amplitude/experiment-go-server/commit/466f8ce6b25c0c75e03289662bae6cddbafead1c))

# [1.9.0](https://github.com/amplitude/experiment-go-server/compare/v1.8.0...v1.9.0) (2025-10-22)


### Features

* allow for better user defined logging behavior with LogLevel and LoggerProvider config fields ([#38](https://github.com/amplitude/experiment-go-server/issues/38)) ([ac795db](https://github.com/amplitude/experiment-go-server/commit/ac795db4cf34b2002930fa140bbc5c823b04f3f7))

# [1.8.0](https://github.com/amplitude/experiment-go-server/compare/v1.7.0...v1.8.0) (2024-11-05)


### Features

* add flag push ([#30](https://github.com/amplitude/experiment-go-server/issues/30)) ([62dad32](https://github.com/amplitude/experiment-go-server/commit/62dad32d54803140893601024e6d3e2c0b087b72))
* support non-string group prop values ([#31](https://github.com/amplitude/experiment-go-server/issues/31)) ([7064c5d](https://github.com/amplitude/experiment-go-server/commit/7064c5d3376a33e321e7016ed10907afb660d998))

# [1.7.0](https://github.com/amplitude/experiment-go-server/compare/v1.6.0...v1.7.0) (2024-08-27)


### Features

* support cohort targeting for local evaluation ([#27](https://github.com/amplitude/experiment-go-server/issues/27)) ([92179de](https://github.com/amplitude/experiment-go-server/commit/92179dec0dcd4103112c26d36272b031ecc582cd))

# [1.6.0](https://github.com/amplitude/experiment-go-server/compare/v1.5.0...v1.6.0) (2024-08-26)


### Features

* **remote.Client:** Add current context to Fetch and FetchV2 ([#29](https://github.com/amplitude/experiment-go-server/issues/29)) ([2113bed](https://github.com/amplitude/experiment-go-server/commit/2113bedccfcefbd7168c8d37e50a10b5bcdc5b3e))

# [1.5.0](https://github.com/amplitude/experiment-go-server/compare/v1.4.0...v1.5.0) (2024-04-19)


### Features

* fetch v2 for remote eval client ([#26](https://github.com/amplitude/experiment-go-server/issues/26)) ([7f7b073](https://github.com/amplitude/experiment-go-server/commit/7f7b0739ebc952533c4832bfdb7659cbd8b2eaa4))

# [1.4.0](https://github.com/amplitude/experiment-go-server/compare/v1.3.2...v1.4.0) (2024-03-07)


### Features

* add method to access flag metadata ([#22](https://github.com/amplitude/experiment-go-server/issues/22)) ([72ae711](https://github.com/amplitude/experiment-go-server/commit/72ae7116a5d54a30e3ef2abe01a09775c8e616f1))

## [1.3.2](https://github.com/amplitude/experiment-go-server/compare/v1.3.1...v1.3.2) (2024-01-29)


### Bug Fixes

* Improve remote evaluation fetch retry logic ([#20](https://github.com/amplitude/experiment-go-server/issues/20)) ([f844a3c](https://github.com/amplitude/experiment-go-server/commit/f844a3c2b1a3358256516708a6b3e1c3b52a1f09))

## [1.3.1](https://github.com/amplitude/experiment-go-server/compare/v1.3.0...v1.3.1) (2024-01-09)


### Bug Fixes

* add nil check when merging local evaluation config ([eedf3e0](https://github.com/amplitude/experiment-go-server/commit/eedf3e0914916901fbd382ba5c9a12807f9e8962))

# [1.3.0](https://github.com/amplitude/experiment-go-server/compare/v1.2.2...v1.3.0) (2023-12-21)


### Bug Fixes

* assignment track defaults and details ([#19](https://github.com/amplitude/experiment-go-server/issues/19)) ([b46239f](https://github.com/amplitude/experiment-go-server/commit/b46239f94b1abfe1e9bcbe5f37acd7b77e70fb55))


### Features

* Golang Local Evaluation V2 ([#18](https://github.com/amplitude/experiment-go-server/issues/18)) ([f0d4504](https://github.com/amplitude/experiment-go-server/commit/f0d4504fb2099287ad5f579630aaaf74b060055d))

## [1.2.2](https://github.com/amplitude/experiment-go-server/compare/v1.2.1...v1.2.2) (2023-09-19)


### Bug Fixes

* Do not track empty assignment events ([#17](https://github.com/amplitude/experiment-go-server/issues/17)) ([fcb0102](https://github.com/amplitude/experiment-go-server/commit/fcb01021f7cf6e86d40f32ec542c0508f1d5efec))

## [1.2.1](https://github.com/amplitude/experiment-go-server/compare/v1.2.0...v1.2.1) (2023-08-29)


### Bug Fixes

* remove unused logging ([#16](https://github.com/amplitude/experiment-go-server/issues/16)) ([1b2153e](https://github.com/amplitude/experiment-go-server/commit/1b2153ee4cd0c2d68be8f5c51c5f9e658a7840b0))

# [1.2.0](https://github.com/amplitude/experiment-go-server/compare/v1.1.3...v1.2.0) (2023-08-25)


### Features

* Automatic assignment Tracking ([#13](https://github.com/amplitude/experiment-go-server/issues/13)) ([96438e5](https://github.com/amplitude/experiment-go-server/commit/96438e5ac0fc091ea322aec02a4058829c859cc2))

## [1.1.3](https://github.com/amplitude/experiment-go-server/compare/v1.1.2...v1.1.3) (2023-08-04)


### Bug Fixes

* evaluate specific flags, topo sort before evaluate ([#14](https://github.com/amplitude/experiment-go-server/issues/14)) ([6b00979](https://github.com/amplitude/experiment-go-server/commit/6b00979857a5bf772d097d838aa581bd3b324eec))

## [1.1.2](https://github.com/amplitude/experiment-go-server/compare/v1.1.1...v1.1.2) (2023-07-19)


### Bug Fixes

* evaluation 1.1.1 fix SIGABRT on json parse error ([#12](https://github.com/amplitude/experiment-go-server/issues/12)) ([326b9a7](https://github.com/amplitude/experiment-go-server/commit/326b9a77e481fadacc17e61e281ef51733eabd3d))

## [1.1.1](https://github.com/amplitude/experiment-go-server/compare/v1.1.0...v1.1.1) (2023-06-13)


### Bug Fixes

* support multiple client instances based on apiKey ([#11](https://github.com/amplitude/experiment-go-server/issues/11)) ([e365735](https://github.com/amplitude/experiment-go-server/commit/e36573555bd672f778607969cb592dcb76a8d368))

# [1.1.0](https://github.com/amplitude/experiment-go-server/compare/v1.0.0...v1.1.0) (2023-03-14)


### Features

* flag dependencies ([#8](https://github.com/amplitude/experiment-go-server/issues/8)) ([64b11bc](https://github.com/amplitude/experiment-go-server/commit/64b11bc1e657d3b2c9ee4e8a0a33132de73b8455))

# [1.0.0](https://github.com/amplitude/experiment-go-server/compare/v0.6.0...v1.0.0) (2022-12-23)


### chore

* fix lint ([#6](https://github.com/amplitude/experiment-go-server/issues/6)) ([dba2b7e](https://github.com/amplitude/experiment-go-server/commit/dba2b7e042a565a286bf902f2adccff43f9c0afe))


### BREAKING CHANGES

* prepare for GA
