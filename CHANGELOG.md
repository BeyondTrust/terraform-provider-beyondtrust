# Changelog

## [1.5.2](https://github.com/BeyondTrust/terraform-provider-beyondtrust/compare/v1.5.1...v1.5.2) (2026-12-17)


### Bug Fixes

* Bump Go to 1.26.11 for GO-2026-6859 ([#151](https://github.com/BeyondTrust/terraform-provider-beyondtrust/issues/151)) ([26e9d5e](https://github.com/BeyondTrust/terraform-provider-beyondtrust/commit/26e9d5eba22e091988744cee40db63ba15707c80))
* bump Go to 1.26.12 and x/net to v0.64.0 for GO-2026-7052, GO-2026-7051, GO-2026-7049 ([#161](https://github.com/BeyondTrust/terraform-provider-beyondtrust/issues/161)) ([7b8a447](https://github.com/BeyondTrust/terraform-provider-beyondtrust/commit/7b8a447e07e497daa78d562f4fd045049406886b))
* **deps:** bump golang.org/x/net to v0.62.0 for CVE-2026-78661 ([#146](https://github.com/BeyondTrust/terraform-provider-beyondtrust/issues/146)) ([e80ac78](https://github.com/BeyondTrust/terraform-provider-beyondtrust/commit/e80ac780cb75a9ad630c82d4283143c34c92c40d))
* send sites[] for workload identity updates; add workload identity data source ([#157](https://github.com/BeyondTrust/terraform-provider-beyondtrust/issues/157)) ([f43e019](https://github.com/BeyondTrust/terraform-provider-beyondtrust/commit/f43e0198d052dcbeef57e098699731b5965a08e7))

## [1.5.1](https://github.com/BeyondTrust/terraform-provider-beyondtrust/compare/v1.5.0...v1.5.1) (2026-11-05)


### Bug Fixes

* Bump Go to 1.26.10 for GO-2026-6809 ([#136](https://github.com/BeyondTrust/terraform-provider-beyondtrust/issues/136)) ([c128bb9](https://github.com/BeyondTrust/terraform-provider-beyondtrust/commit/c128bb96f72a36173779c404a2405a73c2a37adf))

## [1.5.0](https://github.com/BeyondTrust/terraform-provider-beyondtrust/compare/v1.4.1...v1.5.0) (2026-10-15)


### Features

* generate dynamic credentials via ephemeral resources ([#123](https://github.com/BeyondTrust/terraform-provider-beyondtrust/issues/123)) ([8e88ecf](https://github.com/BeyondTrust/terraform-provider-beyondtrust/commit/8e88ecf5cf3c41afc00cf60f7f12f46303835508))


### Bug Fixes

* **deps:** bump golang.org/x/net to v0.60.0 and Go to 1.26.9 ([#130](https://github.com/BeyondTrust/terraform-provider-beyondtrust/issues/130)) ([7731793](https://github.com/BeyondTrust/terraform-provider-beyondtrust/commit/7731793a24f0e6ee61257f2f3d17c3b4b4ae6545))
* make generate actually generates the docs ([#125](https://github.com/BeyondTrust/terraform-provider-beyondtrust/issues/125)) ([4f84799](https://github.com/BeyondTrust/terraform-provider-beyondtrust/commit/4f8479980e4529ad665bfc085efd0d924b4724a3))
* Populate immutable workload identity fields on import ([#132](https://github.com/BeyondTrust/terraform-provider-beyondtrust/issues/132)) ([dda37ff](https://github.com/BeyondTrust/terraform-provider-beyondtrust/commit/dda37ffd09d1eb2d7a2fcfd15caef6ba54cc86c7))

## [1.4.1](https://github.com/BeyondTrust/terraform-provider-beyondtrust/compare/v1.4.0...v1.4.1) (2026-09-29)


### Bug Fixes

* Rename `secrets` to `wlc` ([#117](https://github.com/BeyondTrust/terraform-provider-beyondtrust/issues/117)) ([2120792](https://github.com/BeyondTrust/terraform-provider-beyondtrust/commit/212079284c020ab5c001faafeb3bb50e0158a684))

## [1.4.0](https://github.com/BeyondTrust/terraform-provider-beyondtrust/compare/v1.3.1...v1.4.0) (2026-09-24)


### Features

* add beyondtrust_iam_policy resource for Cedar authorization policies ([#113](https://github.com/BeyondTrust/terraform-provider-beyondtrust/issues/113)) ([e7b6687](https://github.com/BeyondTrust/terraform-provider-beyondtrust/commit/e7b66871899243e51b77764a26b6f6a369346fc2))
* retry 403 on GET for eventually consistent reads ([#112](https://github.com/BeyondTrust/terraform-provider-beyondtrust/issues/112)) ([028d6ff](https://github.com/BeyondTrust/terraform-provider-beyondtrust/commit/028d6ff7a1b76679db8a446a24fb9d044a78cbfc))


### Bug Fixes

* bump golang.org/x/crypto to v0.57.0 for CVE-2026-56854 ([#114](https://github.com/BeyondTrust/terraform-provider-beyondtrust/issues/114)) ([e99a6c1](https://github.com/BeyondTrust/terraform-provider-beyondtrust/commit/e99a6c19344913df233fb91676403179a585d58c))
* bump golang.org/x/mod to v0.40.0 and go toolchain to 1.26.7 ([#110](https://github.com/BeyondTrust/terraform-provider-beyondtrust/issues/110)) ([e92cbc7](https://github.com/BeyondTrust/terraform-provider-beyondtrust/commit/e92cbc789974d8fa34eb4701e9c091374eee81e0))
* static secret resource reads secret_wo from req.Config instead of req.Plan ([#97](https://github.com/BeyondTrust/terraform-provider-beyondtrust/issues/97)) ([214395c](https://github.com/BeyondTrust/terraform-provider-beyondtrust/commit/214395c2c8b7b5edac2a1a7354cef8c7506ac15f))

## [1.3.1](https://github.com/BeyondTrust/terraform-provider-beyondtrust/compare/v1.3.0...v1.3.1) (2026-07-10)


### Bug Fixes

* vulnerability fixes ([#92](https://github.com/BeyondTrust/terraform-provider-beyondtrust/issues/92)) ([0259dbd](https://github.com/BeyondTrust/terraform-provider-beyondtrust/commit/0259dbd6389ad84d0daa9cc87fe20878a9ad516e))

## [1.3.0](https://github.com/BeyondTrust/terraform-provider-beyondtrust/compare/v1.2.1...v1.3.0) (2026-07-10)


### Features

* azure integration and dynamic secret resources ([#89](https://github.com/BeyondTrust/terraform-provider-beyondtrust/issues/89)) ([83a99dc](https://github.com/BeyondTrust/terraform-provider-beyondtrust/commit/83a99dccd5cad09d4bd5b3b153780c85a5accb51))

## [1.2.1](https://github.com/BeyondTrust/terraform-provider-beyondtrust/compare/v1.2.0...v1.2.1) (2026-06-29)


### Bug Fixes

* pass BEYONDTRUST_TEST_AWS_TARGET_ROLE_ARN secret to acceptance tests ([#82](https://github.com/BeyondTrust/terraform-provider-beyondtrust/issues/82)) ([f17e724](https://github.com/BeyondTrust/terraform-provider-beyondtrust/commit/f17e724e6b02579985ba394515e0501f8180ab0e))

## [1.2.0](https://github.com/BeyondTrust/terraform-provider-beyondtrust/compare/v1.1.1...v1.2.0) (2026-06-29)


### Features

* add beyondtrust_auth_workload_identity resource ([#81](https://github.com/BeyondTrust/terraform-provider-beyondtrust/issues/81)) ([8496b50](https://github.com/BeyondTrust/terraform-provider-beyondtrust/commit/8496b50fe5b1030c81cf05721797893a1856db67))


### Bug Fixes

* **deps:** bump golang.org/x/crypto ([#77](https://github.com/BeyondTrust/terraform-provider-beyondtrust/issues/77)) ([dfaf28b](https://github.com/BeyondTrust/terraform-provider-beyondtrust/commit/dfaf28ba0e3a2b6b62b2a9a327afb2f9a53c9c5c))
* **deps:** bump golang.org/x/crypto in tools ([#79](https://github.com/BeyondTrust/terraform-provider-beyondtrust/issues/79)) ([03c7b85](https://github.com/BeyondTrust/terraform-provider-beyondtrust/commit/03c7b85021a5c0ec8e83a92c05237c7a7a4fb9e1))

## [1.1.1](https://github.com/BeyondTrust/terraform-provider-beyondtrust/compare/v1.1.0...v1.1.1) (2026-06-16)


### Bug Fixes

* exclude changelog.md from megalinter ([e0464ab](https://github.com/BeyondTrust/terraform-provider-beyondtrust/commit/e0464abb8451b9dc6ff667c15c3963a5b616a8b2))
* update goreleaser options ([486b390](https://github.com/BeyondTrust/terraform-provider-beyondtrust/commit/486b3907249b9a0fb7418145893295be61325b2e))

## [1.1.0](https://github.com/BeyondTrust/terraform-provider-beyondtrust/compare/v1.0.0...v1.1.0) (2026-06-16)


### Features

* add test cleanup helpers and improve acceptance tests  ([#36](https://github.com/BeyondTrust/terraform-provider-beyondtrust/issues/36)) ([b706953](https://github.com/BeyondTrust/terraform-provider-beyondtrust/commit/b70695393ad3b1109b1e511f68208bc99064813f))
* configure oidc auth for acceptance tests CI ([#45](https://github.com/BeyondTrust/terraform-provider-beyondtrust/issues/45)) ([d272db9](https://github.com/BeyondTrust/terraform-provider-beyondtrust/commit/d272db99afd28ac56b0263c626777019393f53f3))
* implement typed error handling ([#33](https://github.com/BeyondTrust/terraform-provider-beyondtrust/issues/33)) ([ecc6b89](https://github.com/BeyondTrust/terraform-provider-beyondtrust/commit/ecc6b897125ded713b33c69568c68608124d13af))


### Bug Fixes

* Add name and folder path validators with regex patterns ([#53](https://github.com/BeyondTrust/terraform-provider-beyondtrust/issues/53)) ([7762253](https://github.com/BeyondTrust/terraform-provider-beyondtrust/commit/77622537525a92b55a9c75e16488036e4177f1af))
* AWS Dynamic Secret merge-patch semantics for optional fields ([#49](https://github.com/BeyondTrust/terraform-provider-beyondtrust/issues/49)) ([4f3a5cf](https://github.com/BeyondTrust/terraform-provider-beyondtrust/commit/4f3a5cf9e90ed8eb9def0f69b220fae28876c0e3))
* **ci:** pass --repo to SBOM release upload ([#73](https://github.com/BeyondTrust/terraform-provider-beyondtrust/issues/73)) ([77bda66](https://github.com/BeyondTrust/terraform-provider-beyondtrust/commit/77bda66c25273e3e41bcf34df75c71ca8f8effce))
* enable credential validation and remove dead CSRF code ([#60](https://github.com/BeyondTrust/terraform-provider-beyondtrust/issues/60)) ([e016563](https://github.com/BeyondTrust/terraform-provider-beyondtrust/commit/e0165634dce6eef8e3c849a33d245e8ef7e112c7))
* prevent CI/CD script injection via release tag name in promote workflow ([3feaeab](https://github.com/BeyondTrust/terraform-provider-beyondtrust/commit/3feaeab5e276ca37736dd169cdf4975da293a214))
* Secret key deletion in PATCH requests via RFC 7396 merge-patch ([#51](https://github.com/BeyondTrust/terraform-provider-beyondtrust/issues/51)) ([9e48622](https://github.com/BeyondTrust/terraform-provider-beyondtrust/commit/9e486228c80001ed8da68dd037bb817e3fc751be))
* Update Terraform version requirement to 1.11 for write-only attributes ([#48](https://github.com/BeyondTrust/terraform-provider-beyondtrust/issues/48)) ([86c0d9d](https://github.com/BeyondTrust/terraform-provider-beyondtrust/commit/86c0d9d5ea656ea7a8206ba5fa9ec64b4382d709))
* Validate base URL to prevent SSRF via fragment/query injection ([#50](https://github.com/BeyondTrust/terraform-provider-beyondtrust/issues/50)) ([bd3e6e8](https://github.com/BeyondTrust/terraform-provider-beyondtrust/commit/bd3e6e822c852563179c7b6bdb53382af54e3ca2))
