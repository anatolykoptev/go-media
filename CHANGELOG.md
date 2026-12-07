# Changelog

## [0.3.18](https://github.com/anatolykoptev/go-media/compare/v0.3.17...v0.3.18) (2026-12-07)


### Fixed

* **pipeline:** remove the merged file when a DASH rename fails ([#58](https://github.com/anatolykoptev/go-media/issues/58)) ([#69](https://github.com/anatolykoptev/go-media/issues/69)) ([ddbd939](https://github.com/anatolykoptev/go-media/commit/ddbd939df92c78c097e7041030408647980d2d9a))


### Documentation

* bring repository documents up to the repo-standards set ([#62](https://github.com/anatolykoptev/go-media/issues/62)) ([9ebe44e](https://github.com/anatolykoptev/go-media/commit/9ebe44e42868654aa5704479b2f1584e1e9ca4c2))

## [0.3.17](https://github.com/anatolykoptev/go-media/compare/v0.3.16...v0.3.17) (2026-10-10)


### Added

* **youtube:** injectable HTTP client for ox-browser calls ([#59](https://github.com/anatolykoptev/go-media/issues/59)) ([57e417a](https://github.com/anatolykoptev/go-media/commit/57e417a83f585708fe7b80128de77dc400445d9e))

## [0.3.16](https://github.com/anatolykoptev/go-media/compare/v0.3.15...v0.3.16) (2026-10-02)


### Added

* export MergeDASH for external DASH mux ([#45](https://github.com/anatolykoptev/go-media/issues/45)) ([10a7fb5](https://github.com/anatolykoptev/go-media/commit/10a7fb5c79d99cc80febac865a9d06a1747c0a4c))


### Fixed

* **deps:** bump go-threads to v0.10.3 ([#57](https://github.com/anatolykoptev/go-media/issues/57)) ([3e02bd1](https://github.com/anatolykoptev/go-media/commit/3e02bd1bb54c3edce469727bba1b5ed28f3e357c))

## [0.3.15](https://github.com/anatolykoptev/go-media/compare/v0.3.14...v0.3.15) (2026-10-02)


### Fixed

* **deps:** bump go-threads to v0.10.2 ([#54](https://github.com/anatolykoptev/go-media/issues/54)) ([a78e43e](https://github.com/anatolykoptev/go-media/commit/a78e43e52218cdfd7d92703e13b9aeeec989e936))

## [0.3.14](https://github.com/anatolykoptev/go-media/compare/v0.3.13...v0.3.14) (2026-09-25)


### Added

* Options.MaxTotalSize per-call byte budget + propagate source_method ([#50](https://github.com/anatolykoptev/go-media/issues/50)) ([af922a4](https://github.com/anatolykoptev/go-media/commit/af922a478ba24f393ad17b469923040f39210e04))

## [0.3.13](https://github.com/anatolykoptev/go-media/compare/v0.3.12...v0.3.13) (2026-09-25)


### Fixed

* **youtube:** read the yt-dlp sidecar at its real path ([#48](https://github.com/anatolykoptev/go-media/issues/48)) ([eb5877f](https://github.com/anatolykoptev/go-media/commit/eb5877f203ae6b7b1eaee5c546cbf789d36effb4))

## [0.3.12](https://github.com/anatolykoptev/go-media/compare/v0.3.11...v0.3.12) (2026-09-25)


### Added

* **youtube:** DisableKkdai to skip uninterruptible goja tier ([#46](https://github.com/anatolykoptev/go-media/issues/46)) ([8436c3d](https://github.com/anatolykoptev/go-media/commit/8436c3d48a8986fb236691e32fc8bcb430d40464))

## [0.3.11](https://github.com/anatolykoptev/go-media/compare/v0.3.10...v0.3.11) (2026-07-26)


### Fixed

* **instagram:** accept /reels/ and /tv/ post URL forms ([#42](https://github.com/anatolykoptev/go-media/issues/42)) ([ec25298](https://github.com/anatolykoptev/go-media/commit/ec252980f1f6741bf201ae5a584c9725fc24bec6))

## [0.3.10](https://github.com/anatolykoptev/go-media/compare/v0.3.9...v0.3.10) (2026-07-26)


### Added

* **instagram:** carry per-post media for Threads chains ([#41](https://github.com/anatolykoptev/go-media/issues/41)) ([1b2638a](https://github.com/anatolykoptev/go-media/commit/1b2638afdac4c52e28aa925fabf6d5da1092706b))


### Fixed

* bump go-threads to v0.9.1 for GetAuthorChain false-incompleteness fix ([#39](https://github.com/anatolykoptev/go-media/issues/39)) ([f027678](https://github.com/anatolykoptev/go-media/commit/f0276787d5297b425c37d4d7ac3f09b7a24c010d))

## [0.3.9](https://github.com/anatolykoptev/go-media/compare/v0.3.8...v0.3.9) (2026-07-25)


### Added

* **instagram:** merge full Threads author chain into extracted Media ([#36](https://github.com/anatolykoptev/go-media/issues/36)) ([ca91629](https://github.com/anatolykoptev/go-media/commit/ca91629dcf756d0b46f74e1fddbd471dc1ee6e4b))

## [0.3.8](https://github.com/anatolykoptev/go-media/compare/v0.3.7...v0.3.8) (2026-07-25)


### Added

* **instagram:** ordered carousel slide extraction, download, and partial-failure reporting ([#33](https://github.com/anatolykoptev/go-media/issues/33)) ([9daa3e4](https://github.com/anatolykoptev/go-media/commit/9daa3e4fcc1fdd03a6c7ddc2af6ac896ee09391e))

## [0.3.7](https://github.com/anatolykoptev/go-media/compare/v0.3.6...v0.3.7) (2026-07-25)


### Fixed

* **dash:** select only H.264 video representations for Telegram playback ([#31](https://github.com/anatolykoptev/go-media/issues/31)) ([50a7c96](https://github.com/anatolykoptev/go-media/commit/50a7c960f63f05bd2e9ea0cf2d81a463a0435f5f))

## [0.3.6](https://github.com/anatolykoptev/go-media/compare/v0.3.5...v0.3.6) (2026-07-25)


### Fixed

* **dash:** classify bare contentType + prefer FBContentLength ([#29](https://github.com/anatolykoptev/go-media/issues/29)) ([4ebb159](https://github.com/anatolykoptev/go-media/commit/4ebb15982a1a8968fde93bd1c5d78a0941656b24))

## [0.3.5](https://github.com/anatolykoptev/go-media/compare/v0.3.4...v0.3.5) (2026-07-25)


### Added

* **instagram:** DASH manifest parsing + budget-aware quality selection (unlocks 1080p) ([#27](https://github.com/anatolykoptev/go-media/issues/27)) ([a97cbcd](https://github.com/anatolykoptev/go-media/commit/a97cbcd2b900d672f3ac6f042f41aad83abdb4fe))

## [0.3.4](https://github.com/anatolykoptev/go-media/compare/v0.3.3...v0.3.4) (2026-07-24)


### Added

* **stats:** map view/comment/share engagement counts (Instagram + YouTube) ([fabf77f](https://github.com/anatolykoptev/go-media/commit/fabf77f30512178f5c334002eedf0f2137eeebef))


### Changed

* remove duplicate transcribe/openai — use transcribe/gostt ([#25](https://github.com/anatolykoptev/go-media/issues/25)) ([6b6bc40](https://github.com/anatolykoptev/go-media/commit/6b6bc40e0920e36a46c5228fb2f57a8779797c3b))


### Dependencies

* bump go-stt to v0.3.0 ([#23](https://github.com/anatolykoptev/go-media/issues/23)) ([3b74382](https://github.com/anatolykoptev/go-media/commit/3b743823af07d9eefb85603bff21d5925266641d))

## [0.3.3](https://github.com/anatolykoptev/go-media/compare/v0.3.2...v0.3.3) (2026-07-17)


### Added

* clip padding + audio fade at cut boundaries ([#20](https://github.com/anatolykoptev/go-media/issues/20)) ([2c4d899](https://github.com/anatolykoptev/go-media/commit/2c4d899ce702213515132b5e81fc563855dde936))

## [0.3.2](https://github.com/anatolykoptev/go-media/compare/v0.3.1...v0.3.2) (2026-07-17)


### Added

* add video clip extraction from transcription chunks ([#15](https://github.com/anatolykoptev/go-media/issues/15)) ([e63c4d1](https://github.com/anatolykoptev/go-media/commit/e63c4d11e7c27c57be4139b040b30ba9341f6de3))

## [0.3.1](https://github.com/anatolykoptev/go-media/compare/v0.3.0...v0.3.1) (2026-07-17)


### Fixed

* repo-review-council bugs [#1](https://github.com/anatolykoptev/go-media/issues/1)-[#12](https://github.com/anatolykoptev/go-media/issues/12) + CI setup ([#13](https://github.com/anatolykoptev/go-media/issues/13)) ([aa02404](https://github.com/anatolykoptev/go-media/commit/aa02404a0dbbfc862a2b246d745924d19ac94f9f))
