# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project follows [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [3.2.0](https://github.com/create2-labs/cafe-discovery/compare/v3.1.0...v3.2.0) (2026-12-29)


### 🚀 Features

* **api:** order enrichment families on a wallet scan ([#185](https://github.com/create2-labs/cafe-discovery/issues/185)) ([11748b6](https://github.com/create2-labs/cafe-discovery/commit/11748b68f26163222138b4cf7ee98d83a0e34c41))
* **config:** declare the ordered enrichment families per chain ([#177](https://github.com/create2-labs/cafe-discovery/issues/177)) ([6492f3f](https://github.com/create2-labs/cafe-discovery/commit/6492f3fdb784ad715200256c490d9943a3667013))
* **enrichment:** check, reserve, and record an enrichment order ([#182](https://github.com/create2-labs/cafe-discovery/issues/182)) ([4ce9e26](https://github.com/create2-labs/cafe-discovery/commit/4ce9e262da803e24152e6de4e83a6bc2b7d8fed5))
* **enrichment:** map deployer lifecycle and abandon to credit commands ([#181](https://github.com/create2-labs/cafe-discovery/issues/181)) ([27ab1c6](https://github.com/create2-labs/cafe-discovery/commit/27ab1c6e31fd8da115faf10dfed34e2d65580dbf))
* **enrichment:** publish an enrichment order and release its credit on failure ([#184](https://github.com/create2-labs/cafe-discovery/issues/184)) ([7ab1a45](https://github.com/create2-labs/cafe-discovery/commit/7ab1a45920001b76af35e260b7b7320a8a7e7004))
* **plan:** count the credit of an ordered family in the ledger ([#180](https://github.com/create2-labs/cafe-discovery/issues/180)) ([f078476](https://github.com/create2-labs/cafe-discovery/commit/f0784765f273217e5b8d37074746dcba292d6052))
* **scans:** offer the orderable families in the scan detail ([#178](https://github.com/create2-labs/cafe-discovery/issues/178)) ([ce6c109](https://github.com/create2-labs/cafe-discovery/commit/ce6c10915d87a164368009bfa4e126389507b1fe))


### 🐞 Bug Fixes

* **enrichment:** log the scan and enrichment ids when a credit releas… ([#183](https://github.com/create2-labs/cafe-discovery/issues/183)) ([b0be284](https://github.com/create2-labs/cafe-discovery/commit/b0be2842b4cbaff177677cb185d6d34194bbb9aa))
* removed debug msg ([#174](https://github.com/create2-labs/cafe-discovery/issues/174)) ([4ba8cb3](https://github.com/create2-labs/cafe-discovery/commit/4ba8cb3e37098a9c413583471bbd2b1cb447ef57))


### ✨ Polish

* **plan:** remove the unused wallet-only slot methods of the ledger ([#179](https://github.com/create2-labs/cafe-discovery/issues/179)) ([159b5d8](https://github.com/create2-labs/cafe-discovery/commit/159b5d8feb844f64daf7e281641068438eb859bc))

## [3.1.0](https://github.com/create2-labs/cafe-discovery/compare/v3.0.0...v3.1.0) (2026-12-07)


### 🚀 Features

* **api:** expose enrichments in the wallet scan detail ([#173](https://github.com/create2-labs/cafe-discovery/issues/173)) ([74e31ca](https://github.com/create2-labs/cafe-discovery/commit/74e31ca90b70a9153aba01ee0aee322ba1c8b38f))
* **scan:** call the enrichment transition and open-enrichment routes ([#167](https://github.com/create2-labs/cafe-discovery/issues/167)) ([f50a9c9](https://github.com/create2-labs/cafe-discovery/commit/f50a9c9593c5c6a6b3b6093d9928f4befae931a8))
* **scan:** consume the enrichment lifecycle stream ([#171](https://github.com/create2-labs/cafe-discovery/issues/171)) ([e6ffbee](https://github.com/create2-labs/cafe-discovery/commit/e6ffbee777e73cae837e4d7ad797e1e3cf7754d0))
* **scan:** decide enrichment transitions ([#169](https://github.com/create2-labs/cafe-discovery/issues/169)) ([080c2f2](https://github.com/create2-labs/cafe-discovery/commit/080c2f22a2bcbc2877542d6c7a8d9819a3fadd3a))
* **scan:** fail an enrichment after its delay ([#172](https://github.com/create2-labs/cafe-discovery/issues/172)) ([7c0d0b6](https://github.com/create2-labs/cafe-discovery/commit/7c0d0b61911be763ca6688554664115530be1847))
* **scan:** start the included history after an eoa scan ([#170](https://github.com/create2-labs/cafe-discovery/issues/170)) ([3d6c247](https://github.com/create2-labs/cafe-discovery/commit/3d6c247395ce1f01f7babe18d3c2f520528c6796))

## [3.0.0](https://github.com/create2-labs/cafe-discovery/compare/v2.2.1...v3.0.0) (2026-12-03)


### ⚠ BREAKING CHANGES

* **scan:** read the address qualification from persistence ([#159](https://github.com/create2-labs/cafe-discovery/issues/159))

### 🚀 Features

* **api:** expose the address qualification in the wallet scan result ([#165](https://github.com/create2-labs/cafe-discovery/issues/165)) ([2ee99af](https://github.com/create2-labs/cafe-discovery/commit/2ee99af82d1bb658ff29f5dca94c9b942bf8ff47))
* **api:** take the scan chain_ids from the observed chains ([#162](https://github.com/create2-labs/cafe-discovery/issues/162)) ([da8b43a](https://github.com/create2-labs/cafe-discovery/commit/da8b43a9ac716121c682c9d51c118366709bf78e))
* **scan:** read the address qualification from persistence ([#159](https://github.com/create2-labs/cafe-discovery/issues/159)) ([3937e54](https://github.com/create2-labs/cafe-discovery/commit/3937e54fd95eac570a675d710bb6bbb5ac7bcd5a))


### 🐞 Bug Fixes

* **scan:** map only eoa to wallet observations and CBOM ([#161](https://github.com/create2-labs/cafe-discovery/issues/161)) ([fe967dc](https://github.com/create2-labs/cafe-discovery/commit/fe967dc2c9a3bd95e3b01cb72fcb902df12ae385))


### ✨ Polish

* **scan:** delete the fields replaced by the address qualification ([#166](https://github.com/create2-labs/cafe-discovery/issues/166)) ([f250f43](https://github.com/create2-labs/cafe-discovery/commit/f250f4398f3ac26e719204cd3de97674d441319b))

## [2.2.1](https://github.com/create2-labs/cafe-discovery/compare/v2.2.0...v2.2.1) (2026-11-25)


### 🐞 Bug Fixes

* release plase will promote versions bu itself ([#155](https://github.com/create2-labs/cafe-discovery/issues/155)) ([51deca0](https://github.com/create2-labs/cafe-discovery/commit/51deca0c23995cc3b457e08095ea95e77f1f102e))

## [2.2.0](https://github.com/create2-labs/cafe-discovery/compare/v0.2.0-alpha...v2.2.0) (2026-11-25)


### 🚀 Features

* **scan:** send the configured chain_ids in the address scan request ([#153](https://github.com/create2-labs/cafe-discovery/issues/153)) ([6a6056f](https://github.com/create2-labs/cafe-discovery/commit/6a6056fa5941eeddeb08d8bf1387579eaa454bfc))


### 🐞 Bug Fixes

* **auth:** bound the sign-in challenge provider call and return a fixed error on its failures ([#151](https://github.com/create2-labs/cafe-discovery/issues/151)) ([3bf52ce](https://github.com/create2-labs/cafe-discovery/commit/3bf52ce84e83bd17b98ef4af7802ffffdfd6689a))
* govulncheck version ([#148](https://github.com/create2-labs/cafe-discovery/issues/148)) ([f621b3b](https://github.com/create2-labs/cafe-discovery/commit/f621b3b29bae70907e5cb559f15944288005302a))


### ✨ Polish

* remove the unused functions that deadcode reports ([#152](https://github.com/create2-labs/cafe-discovery/issues/152)) ([9058d9e](https://github.com/create2-labs/cafe-discovery/commit/9058d9e9895cdc2915e0782ea45d82a741c40ebd))
* remove the unused wallet observation export ([#150](https://github.com/create2-labs/cafe-discovery/issues/150)) ([8d1a5c6](https://github.com/create2-labs/cafe-discovery/commit/8d1a5c67eaccaaf7b17e60502d92139b8580a6b3))

## [0.2.0-alpha](https://github.com/create2-labs/cafe-discovery/compare/v0.1.1-alpha...v0.2.0-alpha) (2026-11-17)


### Features

* add OpenAPI spec for Discovery API v1 ([#49](https://github.com/create2-labs/cafe-discovery/issues/49)) ([8c4d58b](https://github.com/create2-labs/cafe-discovery/commit/8c4d58b0c7c17fc7f2cd3143962bfd6ddf4fc3f3))
* add scan_usage_events ledger for success-only plan quota ([#83](https://github.com/create2-labs/cafe-discovery/issues/83)) ([5ff462d](https://github.com/create2-labs/cafe-discovery/commit/5ff462dfd2cfb5e1d91ce5245541b195f0506f29))
* allow multiple scan rows per user target ([#65](https://github.com/create2-labs/cafe-discovery/issues/65)) ([f4efd41](https://github.com/create2-labs/cafe-discovery/commit/f4efd41a93d8eb2a9a7f30ad10ce65895a1f8a73))
* atomic success slot on scan completed with stripped over-limit failure ([#86](https://github.com/create2-labs/cafe-discovery/issues/86)) ([fe536f7](https://github.com/create2-labs/cafe-discovery/commit/fe536f70afa0e149dd50041e7b1a5b0b9e0fa14e))
* **auth:** session validation for CPM integration ([#47](https://github.com/create2-labs/cafe-discovery/issues/47)) ([678f330](https://github.com/create2-labs/cafe-discovery/commit/678f330e17075fe4173c384dfee0fff3581dcbaa))
* backfill scan usage ledger from historical successes ([#88](https://github.com/create2-labs/cafe-discovery/issues/88)) ([c577794](https://github.com/create2-labs/cafe-discovery/commit/c57779472ef9ec84663642541558b19337adb6ed))
* benchmark ([#20](https://github.com/create2-labs/cafe-discovery/issues/20)) ([7548e4b](https://github.com/create2-labs/cafe-discovery/commit/7548e4badc1ec2dc3f58493e0ae8807d2320099e))
* block in-flight wallet rescans ([#71](https://github.com/create2-labs/cafe-discovery/issues/71)) ([b0e595d](https://github.com/create2-labs/cafe-discovery/commit/b0e595dcc8b1bbed8df17277ffe14c144d80995a))
* block wallet POST /scan when CPM policy or draft exists (IMM-9) ([#76](https://github.com/create2-labs/cafe-discovery/issues/76)) ([b005c4c](https://github.com/create2-labs/cafe-discovery/commit/b005c4cbb41b02080ccad042df13337d45fd26de))
* build multi arch docker image amd64 and arm64 ([#28](https://github.com/create2-labs/cafe-discovery/issues/28)) ([287fd61](https://github.com/create2-labs/cafe-discovery/commit/287fd618888a72a7ea1d4b3940e5599f856e7bf8))
* **discovery:** add authenticated wallet policy contexts for CPM ([#48](https://github.com/create2-labs/cafe-discovery/issues/48)) ([6063024](https://github.com/create2-labs/cafe-discovery/commit/60630248805c74b0a18ad5a99a9334933302101c))
* **discovery:** canonical wallet address handling and boundary normalization ([#45](https://github.com/create2-labs/cafe-discovery/issues/45)) ([023cc43](https://github.com/create2-labs/cafe-discovery/commit/023cc430bc3c22e57667da1a8df286fe5671a2d1))
* **discovery:** derive deterministic current_pq_posture for wallet o… ([#42](https://github.com/create2-labs/cafe-discovery/issues/42)) ([47a7906](https://github.com/create2-labs/cafe-discovery/commit/47a79069617a24bb8d5a98577151c3fdd6bba8f5))
* **discovery:** enrich v1 scan result for UI parity and TLS defaults ([#56](https://github.com/create2-labs/cafe-discovery/issues/56)) ([09383b5](https://github.com/create2-labs/cafe-discovery/commit/09383b5e4efb6b67f2d5b9fbb4a9a153b5e73ccc))
* **discovery:** export wallet.observed v0.1 et publication NATS (persistence) ([#41](https://github.com/create2-labs/cafe-discovery/issues/41)) ([4b0fea5](https://github.com/create2-labs/cafe-discovery/commit/4b0fea56306cf526aaed0f47f9b6b4f41cc57d24))
* **discovery:** expose v1 CBOM by scan_id on demand (IMM-12) ([#80](https://github.com/create2-labs/cafe-discovery/issues/80)) ([4a7f181](https://github.com/create2-labs/cafe-discovery/commit/4a7f181c29319db33c180c654ffa54f6fbe285b7))
* **discovery:** gate v1 scan deletes with CPM policy reference check ([#53](https://github.com/create2-labs/cafe-discovery/issues/53)) ([bc18000](https://github.com/create2-labs/cafe-discovery/commit/bc18000b0fc3bbb6f4432d49f4439d0fbcb6c86b))
* **discovery:** implement v1 post scan acceptance contract ([#51](https://github.com/create2-labs/cafe-discovery/issues/51)) ([76f3534](https://github.com/create2-labs/cafe-discovery/commit/76f3534a5c81e08fa2915c749e516f3168b69d96))
* **discovery:** PERS-D2b: scan DDL owned by persistence + boot guard ([#104](https://github.com/create2-labs/cafe-discovery/issues/104)) ([2fd7e22](https://github.com/create2-labs/cafe-discovery/commit/2fd7e224e73672e2d327b101fdb1277c75607c52))
* **discovery:** PERS-D6a-delete: Discovery v1 scan DELETE via cafe-persistence ([#106](https://github.com/create2-labs/cafe-discovery/issues/106)) ([834cdd3](https://github.com/create2-labs/cafe-discovery/commit/834cdd332dec2a80c674183a1d68587d22b9436b))
* **discovery:** PERS-D6a-pending — scan pending via cafe-persistence ([#107](https://github.com/create2-labs/cafe-discovery/issues/107)) ([8e1bae3](https://github.com/create2-labs/cafe-discovery/commit/8e1bae3717ea7924302aacb0d0f915d26bbb84f0))
* **discovery:** publish explicit assessment request command over NATS ([#44](https://github.com/create2-labs/cafe-discovery/issues/44)) ([107507a](https://github.com/create2-labs/cafe-discovery/commit/107507a8350c106afac80792051f55440ccd564b))
* **discovery:** route W1/W3 policy refs through cafe-persistence (PERS-D6b) ([#108](https://github.com/create2-labs/cafe-discovery/issues/108)) ([ec0df94](https://github.com/create2-labs/cafe-discovery/commit/ec0df94e5e13dd48d55235fde96103d0f00c70ef))
* **discovery:** v1 wallet and TLS scan lists and scan detail ([#52](https://github.com/create2-labs/cafe-discovery/issues/52)) ([efc6877](https://github.com/create2-labs/cafe-discovery/commit/efc6877d0d0bc7dd8f4166f6ad09823cd1d0538a))
* drop the announced indexer from discovery presence ([#131](https://github.com/create2-labs/cafe-discovery/issues/131)) ([3e6d19b](https://github.com/create2-labs/cafe-discovery/commit/3e6d19ba5f48baa794375851e4b6c1e34e8179dc))
* expose EIP-7702 delegations on Discovery wallet reads ([#125](https://github.com/create2-labs/cafe-discovery/issues/125)) ([4826428](https://github.com/create2-labs/cafe-discovery/commit/4826428d12de332be80f8fc9df2148661266462e))
* Expose internal scan authorization lookup for CPM ([#46](https://github.com/create2-labs/cafe-discovery/issues/46)) ([b7a0076](https://github.com/create2-labs/cafe-discovery/commit/b7a0076c633a1e35330df5a0345e5ee7afa0165e))
* expose used visible and deleted scan counts in usage API ([#87](https://github.com/create2-labs/cafe-discovery/issues/87)) ([d06ced2](https://github.com/create2-labs/cafe-discovery/commit/d06ced2c88273b24778d52bd1459649d11779a84))
* import scan message contracts from cafe-contracts ([#133](https://github.com/create2-labs/cafe-discovery/issues/133)) ([7aeab3f](https://github.com/create2-labs/cafe-discovery/commit/7aeab3f70b31148f859b1e469f46135ca30119c6))
* Plan quota: scan usage ledger repository and counters ([#84](https://github.com/create2-labs/cafe-discovery/issues/84)) ([33ee2f3](https://github.com/create2-labs/cafe-discovery/commit/33ee2f3b3308eb6047d20717e0cc6a5926f4abaf))
* post scan guards on successful plus in-flight and parallel cap ([#85](https://github.com/create2-labs/cafe-discovery/issues/85)) ([c9546f5](https://github.com/create2-labs/cafe-discovery/commit/c9546f5b3cc3f18bdd7aed99fa2d7252ee24189f))
* publish scan requests only after the JetStream ack ([#127](https://github.com/create2-labs/cafe-discovery/issues/127)) ([ca0f485](https://github.com/create2-labs/cafe-discovery/commit/ca0f48550d211b3533c656af3f298bbba421e02f))
* publish wallet recovery and the announced on-chain indexer ([#129](https://github.com/create2-labs/cafe-discovery/issues/129)) ([dc4df3b](https://github.com/create2-labs/cafe-discovery/commit/dc4df3b3a3dcb1941cd1f3808b42207679a1fb14))
* rearchitecture – split worker into Persistence and Scanner services ([#30](https://github.com/create2-labs/cafe-discovery/issues/30)) ([73dab32](https://github.com/create2-labs/cafe-discovery/commit/73dab32d19fbacb55b4165b1e7639f513db9207c))
* reserve scan quota before publishing scan requests ([#126](https://github.com/create2-labs/cafe-discovery/issues/126)) ([abac7b1](https://github.com/create2-labs/cafe-discovery/commit/abac7b19934bf613b588927e903e657edced48b6))
* route v1 scan reads through cafe-persistence (PERS-D6a-read) ([#105](https://github.com/create2-labs/cafe-discovery/issues/105)) ([06a3977](https://github.com/create2-labs/cafe-discovery/commit/06a3977af429717a24025fa3b31a314b90e50168))
* scan history latest completed ([#70](https://github.com/create2-labs/cafe-discovery/issues/70)) ([5e7cdd2](https://github.com/create2-labs/cafe-discovery/commit/5e7cdd293717a4a5960b2286fc07e42a11d84c3a))
* **scan:** acknowledge an abandoned wallet scan ([#138](https://github.com/create2-labs/cafe-discovery/issues/138)) ([b59e77f](https://github.com/create2-labs/cafe-discovery/commit/b59e77f715cfce89fd149ea57519fa4a9417c295))
* **scan:** consume the wallet lifecycle stream ([#137](https://github.com/create2-labs/cafe-discovery/issues/137)) ([5fdde96](https://github.com/create2-labs/cafe-discovery/commit/5fdde96c562f2c207516efd7b7b68080a9f60f62))
* **scan:** map a wallet lifecycle event to a transition ([#135](https://github.com/create2-labs/cafe-discovery/issues/135)) ([94bd7ec](https://github.com/create2-labs/cafe-discovery/commit/94bd7ec450aa67a2e9323c1b8f0d352935f8e333))
* **scanners:** binaires dédiés wallet/tls, images Docker et CI alignés ([6c5524e](https://github.com/create2-labs/cafe-discovery/commit/6c5524e50ee2fec5901daf2838e479f4df11d038))
* **scan:** post one wallet transition request ([#134](https://github.com/create2-labs/cafe-discovery/issues/134)) ([ad7e71d](https://github.com/create2-labs/cafe-discovery/commit/ad7e71d9359db1a6d272119e1ea539cfe39d9a25))
* **scan:** settle a wallet lifecycle delivery ([#136](https://github.com/create2-labs/cafe-discovery/issues/136)) ([0e74f6a](https://github.com/create2-labs/cafe-discovery/commit/0e74f6a4de8b52653eb0a5f64de2a4368e0df198))


### Bug Fixes

* anonymous cannot scan anything ([#26](https://github.com/create2-labs/cafe-discovery/issues/26)) ([6f3ed47](https://github.com/create2-labs/cafe-discovery/commit/6f3ed47cf199da3a862522dafc9c51f3905b471a))
* **auth:** refuse to start without the sign-in challenge secret ([#144](https://github.com/create2-labs/cafe-discovery/issues/144)) ([23b6f2f](https://github.com/create2-labs/cafe-discovery/commit/23b6f2f839bcb00a3ed342cadda07bcad45de508))
* block wallet POST /scan only when persisted policy exists (IMM-W1-4) ([#92](https://github.com/create2-labs/cafe-discovery/issues/92)) ([8c9eefd](https://github.com/create2-labs/cafe-discovery/commit/8c9eefddc387bf59e08b26ac9980d7de738195cf))
* cbom only for completed successful scans ([#89](https://github.com/create2-labs/cafe-discovery/issues/89)) ([34d79c0](https://github.com/create2-labs/cafe-discovery/commit/34d79c06e4b014cccbc9c0b035a808fc8e849815))
* clean up wallet redis paths after scan history migration ([#72](https://github.com/create2-labs/cafe-discovery/issues/72)) ([f9fb4b4](https://github.com/create2-labs/cafe-discovery/commit/f9fb4b42544f65c3f3666add676d5c4248535377))
* correction in the github action to build the docker images ([#22](https://github.com/create2-labs/cafe-discovery/issues/22)) ([c6f499d](https://github.com/create2-labs/cafe-discovery/commit/c6f499dc27edab4e5d2c4210278552a29f246740))
* count scan executions for quota after history model ([#73](https://github.com/create2-labs/cafe-discovery/issues/73)) ([56607fd](https://github.com/create2-labs/cafe-discovery/commit/56607fdc878e9a901ecbb00a8c5319fa229a77bc))
* **deps:** bump brotli and klauspost/compress for GO-2026-6888 and GO-2026-6865 ([#140](https://github.com/create2-labs/cafe-discovery/issues/140)) ([a3501d5](https://github.com/create2-labs/cafe-discovery/commit/a3501d5c947bb9a472155a0d780f97c5d8ddbf08))
* **deps:** raise the flagged module requirements ([#146](https://github.com/create2-labs/cafe-discovery/issues/146)) ([7c78f76](https://github.com/create2-labs/cafe-discovery/commit/7c78f764f958e2a26198ddb885cdd128892ff9ab))
* **deps:** update fiber to v2.52.14 and add v3 migration plan ([#113](https://github.com/create2-labs/cafe-discovery/issues/113)) ([0e53bb5](https://github.com/create2-labs/cafe-discovery/commit/0e53bb5e3bc86d8343b18673a47bafe613ea23e7))
* derive wallet_type only from scanner completion ([#97](https://github.com/create2-labs/cafe-discovery/issues/97)) ([4e4432f](https://github.com/create2-labs/cafe-discovery/commit/4e4432fa84f7e65e33f9ba79d886044f75c0dae1))
* dev and prod ([#21](https://github.com/create2-labs/cafe-discovery/issues/21)) ([1263602](https://github.com/create2-labs/cafe-discovery/commit/1263602944db8cad5d52c59cfa481a28e43e18dd))
* docker image mgt improved ([#29](https://github.com/create2-labs/cafe-discovery/issues/29)) ([f4031ea](https://github.com/create2-labs/cafe-discovery/commit/f4031ea1f28227015cd96c7dac5f5c285e15af78))
* docupdate ([#63](https://github.com/create2-labs/cafe-discovery/issues/63)) ([683eb74](https://github.com/create2-labs/cafe-discovery/commit/683eb74ef529b8cb5cfd1ed93ba44b326d0b306f))
* expose protocol_version in TLS CBOM response ([#32](https://github.com/create2-labs/cafe-discovery/issues/32)) ([ebf3022](https://github.com/create2-labs/cafe-discovery/commit/ebf3022c0ae0a1b8aa05ec6e80e1c8efca5b5bc2))
* force govulncheck version for a better reproductibility ([#147](https://github.com/create2-labs/cafe-discovery/issues/147)) ([9a00ad0](https://github.com/create2-labs/cafe-discovery/commit/9a00ad0c77b89a0712c26d4bb0b2fcd111c0302c))
* gitignore reports/ ([#142](https://github.com/create2-labs/cafe-discovery/issues/142)) ([e60f305](https://github.com/create2-labs/cafe-discovery/commit/e60f305aa4ac442a11ae7e9945b4e4caa70820a4))
* GO-2026-6603 fixed ([#130](https://github.com/create2-labs/cafe-discovery/issues/130)) ([f87c3d2](https://github.com/create2-labs/cafe-discovery/commit/f87c3d27c2b7eedd84f9935a718e595c73089a49))
* **metrics:** clone fasthttp method before Prometheus labels ([#122](https://github.com/create2-labs/cafe-discovery/issues/122)) ([cad33b6](https://github.com/create2-labs/cafe-discovery/commit/cad33b65814fdafcf1887f6ba2059035b3c2ef4e))
* **metrics:** serve /metrics from dedicated Prometheus registry ([#111](https://github.com/create2-labs/cafe-discovery/issues/111)) ([e785980](https://github.com/create2-labs/cafe-discovery/commit/e78598071f2635135b47e9bb283f778abe0dfb47))
* migrate cafe-discovery to gofiber v3.4.0 ([#114](https://github.com/create2-labs/cafe-discovery/issues/114)) ([94782fb](https://github.com/create2-labs/cafe-discovery/commit/94782fb9705266c16fba902387d331d6d2130770))
* minimal fields on plan limit exceeded stub rows (IMM-D3) ([#95](https://github.com/create2-labs/cafe-discovery/issues/95)) ([899eda8](https://github.com/create2-labs/cafe-discovery/commit/899eda8efa91eb0bde19608b59aac4b4b7553608))
* move TLS scanner to its own repository ([#37](https://github.com/create2-labs/cafe-discovery/issues/37)) ([97fe317](https://github.com/create2-labs/cafe-discovery/commit/97fe31750f1a48f44dcb9a5d295fee43d38604e9))
* nats worker ([#27](https://github.com/create2-labs/cafe-discovery/issues/27)) ([3ff2abb](https://github.com/create2-labs/cafe-discovery/commit/3ff2abb26a4f29a331d9d6b0a70d3ba901693434))
* **nats:** keep the URL user-info out of the logs ([#143](https://github.com/create2-labs/cafe-discovery/issues/143)) ([c15f86a](https://github.com/create2-labs/cafe-discovery/commit/c15f86a2e0c2320dafd43a8b8f8ede5433e50d8c))
* nil pointer ([#25](https://github.com/create2-labs/cafe-discovery/issues/25)) ([c4f479b](https://github.com/create2-labs/cafe-discovery/commit/c4f479b12327cf3096e548e0b29816d96cb40c50))
* no default scan status (IMM-D2) ([#94](https://github.com/create2-labs/cafe-discovery/issues/94)) ([8dc5fd1](https://github.com/create2-labs/cafe-discovery/commit/8dc5fd1a397cac37e9277897a66ff009bd75be96))
* OnStarted inserts lifecycle fields only (IMM-D1) ([#93](https://github.com/create2-labs/cafe-discovery/issues/93)) ([602d2ed](https://github.com/create2-labs/cafe-discovery/commit/602d2ed8e354224f56b5e910346ab2ca3a2edcb4))
* persistence image must be checked and too ([#31](https://github.com/create2-labs/cafe-discovery/issues/31)) ([f6127da](https://github.com/create2-labs/cafe-discovery/commit/f6127da504f53462960e44e36842904809a7ca5d))
* persistence service imlage does not need to be built over OQS ([#35](https://github.com/create2-labs/cafe-discovery/issues/35)) ([bacf6bf](https://github.com/create2-labs/cafe-discovery/commit/bacf6bffb7026f1d8dd2d4ae5de8fd7fca85b0b5))
* **postgres:** refuse an unset database credential and pass the settings exactly ([#145](https://github.com/create2-labs/cafe-discovery/issues/145)) ([8c80da4](https://github.com/create2-labs/cafe-discovery/commit/8c80da44d78d5a48a026d27f4698522b2bbfdba4))
* removed old files ([#123](https://github.com/create2-labs/cafe-discovery/issues/123)) ([c1b081e](https://github.com/create2-labs/cafe-discovery/commit/c1b081e48f1c2c8bfe94fc81d238619338e3f2f2))
* removing deadcode ([#100](https://github.com/create2-labs/cafe-discovery/issues/100)) ([d5149a5](https://github.com/create2-labs/cafe-discovery/commit/d5149a5e66967f43573c364e575e0382fcbb8214))
* slim discovery pr1 ([#117](https://github.com/create2-labs/cafe-discovery/issues/117)) ([f9bc8a8](https://github.com/create2-labs/cafe-discovery/commit/f9bc8a8598b5de3aa6568c3c6356f237e84ea3de))
* using caches improves image builds ([#23](https://github.com/create2-labs/cafe-discovery/issues/23)) ([c0f6a49](https://github.com/create2-labs/cafe-discovery/commit/c0f6a49e7c744bda9c056ec7051b50248d94f22d))
* wallet scan history list filters ([#69](https://github.com/create2-labs/cafe-discovery/issues/69)) ([dd84d1c](https://github.com/create2-labs/cafe-discovery/commit/dd84d1c2068fd2de929e8214b84a554da78bdfe5))

## [Unreleased]

### Fixed
- **GET /metrics HTTP 500 (`method="GETT"` duplicates):** Prometheus labels for HTTP metrics no longer keep fasthttp/Fiber request-buffer views. `c.Method()` is cloned before `Next()`, and `canonicalHTTPMethod` / `sanitizeLabelValue` always return owned strings. Without this, buffer reuse corrupted `method` labels (e.g. `GET` → `GETT`), so `/metrics` failed gather with “collected before with the same name and label values”, `cafe-discovery-api` stayed down, and `platform_up` stayed 0.
- **GET /metrics**: serve from a dedicated Prometheus registry (like CPM) instead of `promhttp.Handler()` on the default gatherer, which could return HTTP 500 in the minimal runtime image when `process`/`go` collectors fail. HTTP metric `path` labels now use route templates only (`_unmatched` fallback) with sanitized values to avoid gather errors from high-cardinality or invalid paths.

### Changed
- **Prometheus HTTP metrics** (`internal/metrics/http.go`): the `method` label on `http_requests_total` and `http_request_duration_seconds` is now normalized via `canonicalHTTPMethod`. Only standard RFC 7231 methods are emitted as-is; empty input becomes `UNKNOWN`, anything else becomes `OTHER` to avoid high-cardinality or garbage labels in Grafana/Prometheus.
