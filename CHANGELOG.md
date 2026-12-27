# Changelog

## [3.0.0](https://github.com/claystation/skipbo/compare/v2.1.1...v3.0.0) (2026-12-27)


### ⚠ BREAKING CHANGES

* Clays Spellen Planeet home page with a game picker ([#170](https://github.com/claystation/skipbo/issues/170))

### Features

* Clays Spellen Planeet home page with a game picker ([#170](https://github.com/claystation/skipbo/issues/170)) ([2445fed](https://github.com/claystation/skipbo/commit/2445fed869d3b0dccfc37df69dc2a976bf57f93a))
* **server:** let rooms run any game ([#169](https://github.com/claystation/skipbo/issues/169)) ([f268e2a](https://github.com/claystation/skipbo/commit/f268e2a7d77895883972327c5b300700d9c3d32a))
* **server:** Rummikub rules, scoring and awards ([#171](https://github.com/claystation/skipbo/issues/171)) ([7642184](https://github.com/claystation/skipbo/commit/7642184e40e5b2a0b57aa2706f72baabd6d9c578))
* **web:** launch Clays Cijfer Polonaise ([#176](https://github.com/claystation/skipbo/issues/176)) ([c0ce4f3](https://github.com/claystation/skipbo/commit/c0ce4f3a7d5f846d5a60c68e66ca857c1ed494f8))
* **web:** play Clays Cijfer Polonaise in the browser ([#174](https://github.com/claystation/skipbo/issues/174)) ([d087b18](https://github.com/claystation/skipbo/commit/d087b18d64b111cde1c6c797f92395f74d704e2d))


### Bug Fixes

* **web:** accept Skip-Bo moves after dismissing a refusal ([#175](https://github.com/claystation/skipbo/issues/175)) ([c2685c7](https://github.com/claystation/skipbo/commit/c2685c7132abf4d8f1287295d091aac3118d5f16))

## [2.1.1](https://github.com/claystation/skipbo/compare/v2.1.0...v2.1.1) (2026-12-01)


### Bug Fixes

* **web:** restore table gutters, refresh draw pile backs, stack HUD title ([#121](https://github.com/claystation/skipbo/issues/121)) ([6e34f59](https://github.com/claystation/skipbo/commit/6e34f593c3646f6d2346378c39eac8e5390dc13e))

## [2.1.0](https://github.com/claystation/skipbo/compare/v2.0.0...v2.1.0) (2026-12-01)


### Features

* **web:** wider table gutters and Clays SkipBo Paradijs HUD title ([#117](https://github.com/claystation/skipbo/issues/117)) ([29d8d26](https://github.com/claystation/skipbo/commit/29d8d26add22cf9037c7387a58b95e2a8b68d9ec))


### Bug Fixes

* **web:** copy invite link on insecure origins ([#119](https://github.com/claystation/skipbo/issues/119)) ([34c40b1](https://github.com/claystation/skipbo/commit/34c40b12237deb5ddf1e7a920fd57dbe1c1f9771))
* **web:** move draw pile count below the pile and align its caption ([#120](https://github.com/claystation/skipbo/issues/120)) ([524e0f5](https://github.com/claystation/skipbo/commit/524e0f509c4658490e04a6f81a64183af2f40a34))

## [2.0.0](https://github.com/claystation/skipbo/compare/v1.0.0...v2.0.0) (2026-11-28)


### ⚠ BREAKING CHANGES

* **server:** scrapers must target the new -metrics-addr listener.

### Features

* post-game awards and stats ([#115](https://github.com/claystation/skipbo/issues/115)) ([440cd13](https://github.com/claystation/skipbo/commit/440cd133f91beb7a8849390195c75800fb61fa53))
* **room:** Classic and Quick room settings chosen by the host ([#111](https://github.com/claystation/skipbo/issues/111)) ([7781665](https://github.com/claystation/skipbo/commit/778166500341a9f860df31b862cb9f9192bc603a)), closes [#108](https://github.com/claystation/skipbo/issues/108)
* **room:** one-click rematch with a ready list and rotating start ([#98](https://github.com/claystation/skipbo/issues/98)) ([00aab62](https://github.com/claystation/skipbo/commit/00aab62c0f612c818d2811ffe672da4746ce1855))
* **room:** optional 30 s turn timer with a 10 s warning ([#113](https://github.com/claystation/skipbo/issues/113)) ([28148b2](https://github.com/claystation/skipbo/commit/28148b2ca12e4cebc00f0d6a0cb6042bb8ec4d40)), closes [#109](https://github.com/claystation/skipbo/issues/109)
* **room:** quick reactions during a game ([#106](https://github.com/claystation/skipbo/issues/106)) ([2914c3e](https://github.com/claystation/skipbo/commit/2914c3e997431b45fdfc36e4a54177578b80af09))
* **server:** custom card-back images from a mounted directory ([#114](https://github.com/claystation/skipbo/issues/114)) ([0a98138](https://github.com/claystation/skipbo/commit/0a98138ee602e0b11483f42f799a1c0d8728ab8c))
* **server:** observability polish: close reasons, active games gauge, -log-level ([#103](https://github.com/claystation/skipbo/issues/103)) ([b173fd8](https://github.com/claystation/skipbo/commit/b173fd8ac61e124289b91774d3d5851815444612))
* **server:** serve /metrics only on an opt-in private listener ([#101](https://github.com/claystation/skipbo/issues/101)) ([8e6ef7d](https://github.com/claystation/skipbo/commit/8e6ef7d5e0527ffbb3f8e16d2e5e2a9d0ccc5ea2)), closes [#78](https://github.com/claystation/skipbo/issues/78)
* **web:** rebrand landing screen as Clays SkipBo Paradijs ([#112](https://github.com/claystation/skipbo/issues/112)) ([2482584](https://github.com/claystation/skipbo/commit/2482584b03c7f8e6d8e58f13ce8f58b84bbda97a))
* **web:** view all cards in your discard piles ([#97](https://github.com/claystation/skipbo/issues/97)) ([57a4f4a](https://github.com/claystation/skipbo/commit/57a4f4a2aa0602ca95bbb4eee723f67d32cb31d8))


### Bug Fixes

* **server:** make -seed and -stock-size flag-only ([#100](https://github.com/claystation/skipbo/issues/100)) ([9ff7786](https://github.com/claystation/skipbo/commit/9ff7786d5ddaa86b53314d223ab615738b8aed4d)), closes [#79](https://github.com/claystation/skipbo/issues/79)
* **web:** dim the source card while dragging ([#87](https://github.com/claystation/skipbo/issues/87)) ([b2bdab1](https://github.com/claystation/skipbo/commit/b2bdab112b31724880c6a9cdf9fa3ad450c4e56a))
* **web:** hide the unfinished Light theme option ([#105](https://github.com/claystation/skipbo/issues/105)) ([99ba176](https://github.com/claystation/skipbo/commit/99ba176912eff5a9d8d66af73e6e7c301f234808))
* **web:** make primary button labels readable ([#86](https://github.com/claystation/skipbo/issues/86)) ([c94dd81](https://github.com/claystation/skipbo/commit/c94dd81655a6b4d75df2923efe46f0e38cf3eb2e))
* **web:** settings cross-tab sync, outside-click dismissal, deferred volume writes ([#99](https://github.com/claystation/skipbo/issues/99)) ([f21a13e](https://github.com/claystation/skipbo/commit/f21a13eb73a755e2ace3c2b7ba20f4ae265ceda8))

## 1.0.0 (2026-11-18)


### Features

* add multi-stage Dockerfile, compose file and embedded frontend ([a309a68](https://github.com/claystation/skipbo/commit/a309a68a76fc07e38dbec4eeac7ffa1cd054d6f3))
* add multi-stage Dockerfile, compose file and embedded frontend ([678b3ba](https://github.com/claystation/skipbo/commit/678b3ba1e99e51c48f60eba23d5af29c0db30bc1))
* **game:** cards, seedable deck and 2-4 player setup ([730bad0](https://github.com/claystation/skipbo/commit/730bad03cbea8e2f1f7a9df6b10c55fedfd6331a)), closes [#21](https://github.com/claystation/skipbo/issues/21)
* **game:** moves and validation (build, discard, draw, pile clearing) ([1b2ec66](https://github.com/claystation/skipbo/commit/1b2ec66a5f40e86543892c37dc8d6657426e7b48)), closes [#22](https://github.com/claystation/skipbo/issues/22)
* **game:** per-player view redaction and JSON serialisation ([8e76df2](https://github.com/claystation/skipbo/commit/8e76df2af069f1f16467ccb639514a0e3338a96a)), closes [#24](https://github.com/claystation/skipbo/issues/24)
* **game:** turn flow, win condition and edge cases ([11b7828](https://github.com/claystation/skipbo/commit/11b78286bfd0a9718255e7f7644bab8c69dc08cd)), closes [#23](https://github.com/claystation/skipbo/issues/23)
* **protocol:** wire protocol spec, TypeScript types and fixtures ([#58](https://github.com/claystation/skipbo/issues/58)) ([9a46d5f](https://github.com/claystation/skipbo/commit/9a46d5f5c25c97c07beb217ef28ca75ff52c1569))
* **room,web:** game over screen and rematch ([90f6ae7](https://github.com/claystation/skipbo/commit/90f6ae77f83673f73f848a3c3dec56cbc954b462))
* **room:** intent handling from engine to per-player broadcast ([#61](https://github.com/claystation/skipbo/issues/61)) ([e0e67fc](https://github.com/claystation/skipbo/commit/e0e67fca9dae741865fceda3587e039ad343b282))
* **room:** rejoin, disconnect grace period and room cleanup ([#62](https://github.com/claystation/skipbo/issues/62)) ([f73915f](https://github.com/claystation/skipbo/commit/f73915f03767d22b8753118b782053cc9754b8c6))
* **room:** rooms with create/join by code, lobby and host start ([#60](https://github.com/claystation/skipbo/issues/60)) ([da76643](https://github.com/claystation/skipbo/commit/da76643c196889f4564f7e951f00c86b28357ec0))
* **server:** hardening with size and rate limits, connection and room caps ([#63](https://github.com/claystation/skipbo/issues/63)) ([62c3a6c](https://github.com/claystation/skipbo/commit/62c3a6c7f0159c9d7c64e30ae1d07064383fea97))
* **server:** HTTP and WebSocket endpoint with heartbeat ([#59](https://github.com/claystation/skipbo/issues/59)) ([7ba0ff6](https://github.com/claystation/skipbo/commit/7ba0ff6497aea01ef9847cf2b1fe2e104788e285))
* **server:** structured logs, /metrics and room stats ([#75](https://github.com/claystation/skipbo/issues/75)) ([149ca92](https://github.com/claystation/skipbo/commit/149ca92923411e037a8c6bf707ac5078c5d38c6f))
* **web:** animations for plays, pile clears and turn changes ([48d0883](https://github.com/claystation/skipbo/commit/48d0883a30dc954af728c3972cea888f9a41e857))
* **web:** design tokens and components from the design round ([#65](https://github.com/claystation/skipbo/issues/65)) ([9edad13](https://github.com/claystation/skipbo/commit/9edad131e44d880a862dc8cbcde2b1244b75a4f5))
* **web:** dev gallery driven by protocol fixtures ([#66](https://github.com/claystation/skipbo/issues/66)) ([97983b6](https://github.com/claystation/skipbo/commit/97983b6c07a15a34ac04ece5df78839825f71188))
* **web:** landing, create/join and lobby screens ([c5a5f4d](https://github.com/claystation/skipbo/commit/c5a5f4dec28f504c898fed8aa0a9c84cbbdcaca9))
* **web:** live game table for 2, 3 and 4 players ([849f046](https://github.com/claystation/skipbo/commit/849f046f8e93b336070d81eb37a752f084058f1f)), closes [#37](https://github.com/claystation/skipbo/issues/37)
* **web:** responsive table and accessibility pass ([77554c5](https://github.com/claystation/skipbo/commit/77554c5cd76ee32ce7a39f66d88331236e1578ab)), closes [#41](https://github.com/claystation/skipbo/issues/41)
* **web:** scaffold React + TypeScript + Vite frontend ([4b246dc](https://github.com/claystation/skipbo/commit/4b246dcc242c4ad8509e4cfd27a76ab4768c1fca))
* **web:** scaffold React + TypeScript + Vite frontend ([ccb0667](https://github.com/claystation/skipbo/commit/ccb0667ea69033243ea1f784c08fbc8d20116a54))
* **web:** select, legal-target highlight, click and drag to play ([b87837f](https://github.com/claystation/skipbo/commit/b87837f08e62b3c99b6e65f1d1be2698d58024c2))
* **web:** sound effects and settings panel ([#74](https://github.com/claystation/skipbo/issues/74)) ([577b452](https://github.com/claystation/skipbo/commit/577b4529edc87c1ac3b45fc3e140a3ae4cc0d9f0))
* **web:** WebSocket client, state store and reconnect logic ([40f0964](https://github.com/claystation/skipbo/commit/40f0964f800df0379f07d318f816be120fc42fa7))


### Bug Fixes

* **game:** bound config sizes before multiplying; fuzz targets the current player ([fd64877](https://github.com/claystation/skipbo/commit/fd64877887a4eb204cbc464b7c495a92c214f7b5))
* **game:** keep own empty hand explicit in views; count recycle in drawCount ([855ec61](https://github.com/claystation/skipbo/commit/855ec617036c199401361966abe2c1e11f647889))
* **game:** require draw pile to cover a hand, document wild storage ([b409361](https://github.com/claystation/skipbo/commit/b40936138d63aa5e16c8c5b51a8c3b3349ead76d))
* **game:** reshuffle recycle pile into draw pile when it runs out ([2525c9c](https://github.com/claystation/skipbo/commit/2525c9c18ee6d6a92671a2bd3b9f81aba02f1ffe))
* **server:** ignore write errors in /metrics to satisfy errcheck ([#85](https://github.com/claystation/skipbo/issues/85)) ([5c7ac99](https://github.com/claystation/skipbo/commit/5c7ac99b73c39b08bf355c2ed190c0993060718c))
* **server:** reject non-GET/HEAD requests on static routes ([0c88a6f](https://github.com/claystation/skipbo/commit/0c88a6f4ce6ef8b83ef72d6f54ebf3345b560d31))
* wait for graceful shutdown, add idle timeout and 404 test ([9a2f7fa](https://github.com/claystation/skipbo/commit/9a2f7fa63410e1b15ec234af11685cc41d54bdb3))
