# Release Tree Manifest - Commercial Readiness Team Audit

Generated UTC: 2026-06-28T01:58:57Z
Generated Local: 2026-06-28T09:58:57+0800
Repository: /Users/libo/Work/projects/code/tools/new-api-team-audit-worktree
HEAD: 9b9b19e9d2b42d1ddeaf72ba8b41c692c8d1caab

## Toolchain
```
go version go1.26.1 darwin/arm64
1.3.6
v24.11.1
oh-my-codex v0.18.16
Node.js v24.11.1
Platform: darwin arm64
tmux 3.6b
```

## Git status --short
```
 M .github/workflows/docker-build.yml
 M .github/workflows/docker-image-alpha.yml
 M .github/workflows/docker-image-nightly.yml
 M .github/workflows/electron-build.yml
 M .github/workflows/release.yml
 M Dockerfile
 M common/constants.go
 M common/crypto.go
 M common/env.go
 M common/init.go
 M common/redis.go
 M common/sys_log.go
 M constant/context_key.go
 M constant/env.go
 M controller/custom_oauth.go
 M controller/log.go
 M controller/model.go
 M controller/relay.go
 M controller/setup.go
 M controller/task.go
 M controller/token.go
 M controller/topup_creem.go
 M controller/topup_stripe.go
 M controller/topup_waffo.go
 M controller/topup_waffo_pancake.go
 M controller/user.go
 M controller/video_proxy.go
 M dto/openai_request.go
 M go.mod
 M go.sum
 M main.go
 M middleware/auth.go
 M middleware/cors.go
 M middleware/recover.go
 M middleware/request_body_limit.go
 M model/channel.go
 M model/errors.go
 M model/log.go
 M model/main.go
 M model/model_meta.go
 M model/option.go
 M model/subscription.go
 M model/token.go
 M model/user.go
 M model/user_cache.go
 M oauth/generic.go
 M relay/channel/baidu/adaptor.go
 M relay/channel/claude/relay-claude.go
 M relay/channel/cloudflare/adaptor.go
 M relay/channel/cohere/adaptor.go
 M relay/channel/dify/adaptor.go
 M relay/channel/jina/adaptor.go
 M relay/channel/mistral/adaptor.go
 M relay/channel/mokaai/adaptor.go
 M relay/channel/palm/adaptor.go
 M relay/channel/tencent/adaptor.go
 M relay/channel/xai/adaptor.go
 M relay/channel/xunfei/adaptor.go
 M relay/channel/zhipu/adaptor.go
 M router/api-router.go
 M router/relay-router.go
 M service/billing_session.go
 M service/channel_select.go
 M service/task_polling.go
 M service/text_quota.go
 M web/classic/src/components/auth/LoginForm.jsx
 M web/classic/src/components/auth/RegisterForm.jsx
 M web/default/src/components/layout/components/app-header.tsx
 M web/default/src/components/layout/components/app-sidebar.tsx
 M web/default/src/components/layout/components/authenticated-layout.tsx
 M web/default/src/components/layout/components/footer.tsx
 M web/default/src/components/layout/components/header.tsx
 M web/default/src/components/layout/components/nav-group.tsx
 M web/default/src/components/layout/components/public-header.tsx
 M web/default/src/components/layout/components/public-layout.tsx
 M web/default/src/components/layout/components/section-page-layout.tsx
 M web/default/src/components/layout/components/system-brand.tsx
 M web/default/src/components/notification-popover.tsx
 M web/default/src/components/ui/sidebar.tsx
 M web/default/src/features/auth/api.ts
 M web/default/src/features/auth/auth-layout.tsx
 M web/default/src/features/auth/components/oauth-providers.tsx
 M web/default/src/features/auth/components/terms-footer.tsx
 M web/default/src/features/auth/sign-in/index.tsx
 M web/default/src/features/auth/sign-up/index.tsx
 M web/default/src/features/channels/components/channels-table.tsx
 M web/default/src/features/channels/components/drawers/channel-mutate-drawer.tsx
 M web/default/src/features/channels/constants.ts
 M web/default/src/features/channels/lib/channel-form-errors.ts
 M web/default/src/features/channels/lib/channel-form.ts
 M web/default/src/features/channels/types.ts
 M web/default/src/features/dashboard/api.ts
 M web/default/src/features/dashboard/components/overview/overview-dashboard.tsx
 M web/default/src/features/dashboard/components/overview/summary-cards.tsx
 M web/default/src/features/dashboard/components/ui/panel-wrapper.tsx
 M web/default/src/features/dashboard/index.tsx
 M web/default/src/features/dashboard/types.ts
 M web/default/src/features/home/components/sections/cta.tsx
 M web/default/src/features/home/components/sections/features.tsx
 M web/default/src/features/home/components/sections/hero.tsx
 M web/default/src/features/home/components/sections/how-it-works.tsx
 M web/default/src/features/home/components/sections/stats.tsx
 M web/default/src/features/home/index.tsx
 M web/default/src/features/keys/components/api-keys-mutate-drawer.tsx
 M web/default/src/features/keys/components/api-keys-table.tsx
 M web/default/src/features/keys/lib/api-key-form.ts
 M web/default/src/features/keys/types.ts
 M web/default/src/features/profile/components/profile-header.tsx
 M web/default/src/features/profile/components/tabs/notification-tab.tsx
 M web/default/src/features/profile/index.tsx
 M web/default/src/features/profile/types.ts
 M web/default/src/features/system-settings/general/quota-settings-section.tsx
 M web/default/src/features/system-settings/general/system-behavior-section.tsx
 M web/default/src/features/system-settings/integrations/monitoring-settings-section.tsx
 M web/default/src/features/system-settings/operations/index.tsx
 M web/default/src/features/system-settings/operations/section-registry.tsx
 M web/default/src/features/system-settings/types.ts
 M web/default/src/features/usage-logs/api.ts
 M web/default/src/features/usage-logs/components/columns/common-logs-columns.tsx
 M web/default/src/features/usage-logs/components/common-logs-filter-bar.tsx
 M web/default/src/features/usage-logs/components/common-logs-stats.tsx
 M web/default/src/features/usage-logs/components/compact-date-time-range-picker.tsx
 M web/default/src/features/usage-logs/components/dialogs/user-info-dialog.tsx
 M web/default/src/features/usage-logs/components/logs-filter-toolbar.tsx
 M web/default/src/features/usage-logs/components/usage-logs-mobile-card.tsx
 M web/default/src/features/usage-logs/components/usage-logs-table.tsx
 M web/default/src/features/usage-logs/constants.ts
 M web/default/src/features/usage-logs/index.tsx
 M web/default/src/features/usage-logs/lib/columns.ts
 M web/default/src/features/usage-logs/lib/filter.ts
 M web/default/src/features/usage-logs/lib/utils.ts
 M web/default/src/features/usage-logs/section-registry.tsx
 M web/default/src/features/usage-logs/types.ts
 M web/default/src/features/users/api.ts
 M web/default/src/features/users/components/data-table-row-actions.tsx
 M web/default/src/features/users/components/users-columns.tsx
 M web/default/src/features/users/components/users-mutate-drawer.tsx
 M web/default/src/features/users/components/users-table.tsx
 M web/default/src/features/users/index.tsx
 M web/default/src/features/users/lib/user-form.ts
 M web/default/src/features/users/types.ts
 M web/default/src/features/wallet/components/dialogs/transfer-dialog.tsx
 M web/default/src/features/wallet/components/recharge-form-card.tsx
 M web/default/src/features/wallet/components/wallet-stats-card.tsx
 M web/default/src/hooks/use-sidebar-config.ts
 M web/default/src/hooks/use-sidebar-data.ts
 M web/default/src/hooks/use-sidebar-view.ts
 M web/default/src/i18n/locales/_reports/_sync-report.json
 M web/default/src/i18n/locales/en.json
 M web/default/src/i18n/locales/fr.json
 M web/default/src/i18n/locales/ja.json
 M web/default/src/i18n/locales/ru.json
 M web/default/src/i18n/locales/vi.json
 M web/default/src/i18n/locales/zh.json
 M web/default/src/i18n/static-keys.ts
 M web/default/src/lib/format.ts
 M web/default/src/routeTree.gen.ts
 M web/default/src/routes/_authenticated/usage-logs/$section.tsx
 M web/default/src/styles/index.css
 M web/default/src/styles/theme.css
?? .env.geo-filter.example
?? .env.production.example
?? .env.task-polling.example
?? .github/workflows/security.yml
?? .golangci.yml
?? .omo/
?? Dockerfile.secure
?? common/crypto_password_migration_test.go
?? common/log_sanitizer.go
?? common/secret_validator.go
?? common/secure_random.go
?? common/validator.go
?? controller/channel_status.go
?? controller/concurrent_status.go
?? controller/dashboard.go
?? controller/geo.go
?? controller/user_group.go
?? controller/user_session_test.go
?? debug-menu-issue.md
?? docs/DDoS安全方案-落地改造清单.md
?? docs/IP地理位置访问控制-WEB页面提示.md
?? docs/IP地理位置访问控制-实施报告.md
?? docs/IP地理位置访问控制-快速部署.md
?? docs/IP地理位置访问控制方案.md
?? docs/P0修复执行总结.md
?? docs/P0修复测试报告.md
?? docs/P0安全修复说明.md
?? docs/P0完整修复测试报告.md
?? docs/P1修复执行总结.md
?? docs/PackyAPI风格新UI全站整改方案.md
?? docs/database-backup.md
?? docs/decision-record-privacy-filter.md
?? docs/parse_codex.py
?? docs/parse_sub2api.py
?? docs/sub2api借鉴建议-完整分析.md
?? docs/subscription-group-restriction.md
?? docs/team-100-sub2api.json
?? docs/兑换码功能说明.md
?? docs/分析/
?? docs/分组更新问题分析.md
?? docs/前端实现指南-并发控制.md
?? docs/双层并发控制-完整实现.md
?? docs/后续优化建议.md
?? docs/安全加固方案.md
?? docs/实时统计仪表板-完整实现.md
?? docs/密码加密-登录失败排查.md
?? docs/密码加密实施说明.md
?? docs/并发与速率限制功能详解.md
?? docs/当前用户级并发限制说明.md
?? docs/快速实施指南.md
?? docs/新UI代码问题分析.md
?? docs/新UI修正版实现.md
?? docs/方案3实施文档.md
?? docs/旧用户密码迁移方案.md
?? docs/用户并发控制-完整实现总结.md
?? docs/用户级别倍率设置详解.md
?? docs/第1阶段优化总结.md
?? docs/第2阶段优化总结.md
?? docs/第3阶段优化总结.md
?? docs/经典UI兑换码功能对比.md
?? docs/落地实施方案.md
?? docs/轮询优化-快速参考.md
?? docs/轮询优化实施报告.md
?? docs/轮询优化方案.md
?? docs/轮询策略对比分析-new-api-vs-sub2api.md
?? docs/需求1-2-代码实现.md
?? docs/需求1-2-快速指南.md
?? docs/需求1-2-最终实施方案.md
?? docs/需求1-2-经典UI实现.md
?? docs/需求分析与评估报告.md
?? dto/dashboard.go
?? home-base-url-card-packy-match.png
?? home-base-url-card.png
?? home-base-url-rerank-compact.png
?? middleware/audit_enhanced.go
?? middleware/audit_enhanced.go.bak
?? middleware/concurrent_limit.go
?? middleware/geo_filter.go
?? middleware/metrics.go
?? middleware/rate_limit_profiles.go
?? middleware/security_headers.go
?? middleware/session_timeout.go
?? middleware/validator.go
?? middleware/validator.go.bak
?? migrations/
?? model/channel_status.go
?? model/log_filter_test.go
?? model/user_group.go
?? model/user_group_migration.go
?? model/user_search_test.go
?? notification-dialog-final.png
?? notification-dialog-fixed.png
?? notification-dialog-like-reference.png
?? notification-dialog-radius-10px.png
?? notification-dialog-reference-final.png
?? notification-dialog-tabs.png
?? notification-dialog-target-size.png
?? packy-console-dashboard.png
?? packy-console-personal.png
?? packy-console-token.png
?? packy-console-topup.png
?? public-header-fixed-unchanged-scroll.png
?? public-header-scrolled-flat.png
?? scripts/
?? service/dashboard_service.go
?? web/classic/src/helpers/password.js
?? web/default/src/features/channel-status/
?? web/default/src/features/dashboard/components/realtime/
?? web/default/src/features/users/components/user-details-dialog.tsx
?? web/default/src/i18n/locales/_reports/ja.untranslated.json
?? web/default/src/i18n/locales/_reports/ru.untranslated.json
?? web/default/src/i18n/locales/_reports/zh.untranslated.json
?? web/default/src/lib/password.ts
?? web/default/src/routes/_authenticated/channel-status.tsx
?? web/default/src/routes/_authenticated/realtime-stats.tsx
```

## Dirty tracked file content hashes (git hash-object)
```
3a77ee00b8718c5d571d9fc09df1b98eb647444c  .github/workflows/docker-build.yml
d6f6664d11a69b68b313ab060d6b50377facdba9  .github/workflows/docker-image-alpha.yml
028fb0b13c37d75225e18b45980f11e07b7b8c0c  .github/workflows/docker-image-nightly.yml
524c83891a380bb585172fa145a30f4fc08a34c0  .github/workflows/electron-build.yml
63655a8ebb905912e6f849b3496830d2304a5062  .github/workflows/release.yml
d5c2ebe0c882fb64f440704bb85b6e674954dd90  Dockerfile
2b882245d439d94131fba034372c4c70362a460e  common/constants.go
12d6d7d6c092d3c0a7f8aefb5411cfac9393d529  common/crypto.go
f40b0e208379e74415e74a14a4863a516a737ee9  common/env.go
49dc171cea64d288aefe1b11403e0805b5eb4971  common/init.go
6c4e18a88783b78813ef72ffe90c4a416c3bc4c1  common/redis.go
3a4e2bf9d9ecd988ce0803eaef5397ffba67888e  common/sys_log.go
e21d7187e1c4c41f7c7a515c94799b40249956c0  constant/context_key.go
3fd41f45b40aaf87bb56a4e473e355f6f8717f76  constant/env.go
2349fba48fb2f4bc6a7eedba10e812d3b1309873  controller/custom_oauth.go
494e85e8894f37875706e009fd502d7007bbbb89  controller/log.go
de936358af7463bab2e8fe88b2996aff7368a3ed  controller/model.go
87475393f7db2e1aa4b0d4537505c97c00c467b3  controller/relay.go
1b72986b6f867262c17d6e0854486763fa6e2847  controller/setup.go
9a677aa077ccc3ff3f54f901294e235e05c06090  controller/task.go
4ed23db18c1b4e706853a8cd36b6fc5b94078731  controller/token.go
7c42627d610cf163178299bf5a66249ad7e7d93e  controller/topup_creem.go
ebe4d64adcc13a1e2cc3e3825b8625e20775d147  controller/topup_stripe.go
d462b779f3de860dc11e1592f5748279174106d6  controller/topup_waffo.go
d2eb8e962b7d2d9158a3cc3a31066d7cafd09c4a  controller/topup_waffo_pancake.go
a0a2130298c189781764d0cdfe8a4b4fc33cc599  controller/user.go
1044668c7f2dbd6358e0e5e01ffa2b356a70966f  controller/video_proxy.go
eb3d7c3c84a29a815e6d8c34347165808947839c  dto/openai_request.go
af65bb849f7ff8165e594ff653e8d970dc1e324d  go.mod
5368697e39523ff94c47e42564614400a19477d4  go.sum
6e09e7fd2179a1af6494b064a2dc94c7dd04b9f2  main.go
f76264a269183ec9ddffa4c4865effad754f736b  middleware/auth.go
93e217a8f26d24e0cd246973d2ff973b02b7becf  middleware/cors.go
4496574250d43ab43fe14a52b9463e73869c10c5  middleware/recover.go
5aa67ee36d43188cae7fd8da37ddc63be811cd4d  middleware/request_body_limit.go
d5a7bb1b74598aa229ee24bf4b4252330a2e2dd1  model/channel.go
09b2afade224032d5008495683100e07c96accf0  model/errors.go
0e858ebf85d011c00d595a715729071499a6bd07  model/log.go
91434450de093c4b364b6f7f3bc020e503dc1d5a  model/main.go
78211dafbc19166aabb7440923087ee30c3aeab7  model/model_meta.go
937dcfdfe9acf3e8ffd8487bc53e0e4a4e952041  model/option.go
517112e5f1d78fdb1c6eea287672aa4513b35ecb  model/subscription.go
642fb9b2bd0d9f0f9016d9bf85b98f237a03742d  model/token.go
e147e5d1caa7e8a236a0a9764ac006891b8e0836  model/user.go
7d6254cb67d7443c4ad1e708e928bffd74729c53  model/user_cache.go
ac717c32e995790d5f2f8491eb8ba5294108e87d  oauth/generic.go
5af2f47d7817977cc726230c13ad6fcad7b69d10  relay/channel/baidu/adaptor.go
3449fae07b981e0997f6e9c78a5d65cc4ad60c09  relay/channel/claude/relay-claude.go
805d60efeee7f42aad732cf1f4c3c8ebca542403  relay/channel/cloudflare/adaptor.go
58bbebd23e7e1d9a5177e8e9d2bbec403d483727  relay/channel/cohere/adaptor.go
1c6d0c7c3f1f79b7aa370824c8da61c40ae2a257  relay/channel/dify/adaptor.go
d4d58e16edb0dda2656622b605c65c3f6b6d1c78  relay/channel/jina/adaptor.go
84c81c82ace69e90e17fcf56b14395cdae8d2541  relay/channel/mistral/adaptor.go
a77c239ddca14e80af3778180433a341a8e90207  relay/channel/mokaai/adaptor.go
24a61fce54cbd80e214dea25c539553c344d9bcd  relay/channel/palm/adaptor.go
18d8fbd4bf231acfdad670ea596b6f07c5afb9d7  relay/channel/tencent/adaptor.go
5fa320c58b38c9a537007891af4d7d6095d19aa6  relay/channel/xai/adaptor.go
83de2f45c20f62abc37039fdf8ad3f8e4881ec97  relay/channel/xunfei/adaptor.go
89f711bf9471dd446d36b9f1759952c0c57ac4c7  relay/channel/zhipu/adaptor.go
9f0e117c0e9cf4ff790f7d4802338adc276fadf2  router/api-router.go
57c30b61583d9f35509dff7a52c2ec7b3135eb99  router/relay-router.go
b174c6899dee1f76ece908e2b87941e9f2475095  service/billing_session.go
751db92165dbbf62c4b515fc6659a09deaedb869  service/channel_select.go
50efbf6e40237d0778917bc49b1407a33867c5f3  service/task_polling.go
c27b8b5e442203178c67d6a268c236fa399c38e0  service/text_quota.go
39f0739d17bb06705ceaf2da48a2928742c8a102  web/classic/src/components/auth/LoginForm.jsx
a149104ffbd4bc842ad1aaa111905cbd06282fde  web/classic/src/components/auth/RegisterForm.jsx
93f5fb64c312632ab5014ec519712d518f0534a1  web/default/src/components/layout/components/app-header.tsx
2259a4e32b8d716021ce4cdd9cd900aa36337132  web/default/src/components/layout/components/app-sidebar.tsx
00576303ec1c72b6ae69628197a16ffa84c62b09  web/default/src/components/layout/components/authenticated-layout.tsx
8996b341de9caac3f91a9c02ec92b06d4ffebbba  web/default/src/components/layout/components/footer.tsx
a05bf7d5223158c0ed1bdebfa0be92e69ce655e8  web/default/src/components/layout/components/header.tsx
72253346fb9d5f2acf59ad29df76b2d5992df94c  web/default/src/components/layout/components/nav-group.tsx
9e8bebd76d9822ec906449156d459fabed01a7e6  web/default/src/components/layout/components/public-header.tsx
7274c7508f275818c358c532bc55194ab43643bf  web/default/src/components/layout/components/public-layout.tsx
4a876055272de676d0c1aa9858387a880a1f0225  web/default/src/components/layout/components/section-page-layout.tsx
8f81ab7a3521a8eaa271fc8b539a43a88e110330  web/default/src/components/layout/components/system-brand.tsx
45a59808de4fe83bf550b8ddd21a18bb996ee94e  web/default/src/components/notification-popover.tsx
1c35b0e7a09e86f180767b9705cb15af6cd5d424  web/default/src/components/ui/sidebar.tsx
a40e3fdeb960001a7d4ac20d4863dceba28aa3b7  web/default/src/features/auth/api.ts
1149161ccc7e6d19ec67d0bd162a81ba2fe393aa  web/default/src/features/auth/auth-layout.tsx
a19fe4a84507085cb9104fd9b97f8d8c3206c077  web/default/src/features/auth/components/oauth-providers.tsx
55150309e4733675ce70d600f32f837fb6e8dc04  web/default/src/features/auth/components/terms-footer.tsx
c2664a9c565f3b3e67ca057a83bedc89ee3aaf2f  web/default/src/features/auth/sign-in/index.tsx
a677710e39b02cb7f5f6796dc9072bffe764de84  web/default/src/features/auth/sign-up/index.tsx
920d6160f0ee2f9be8fb36678aa13c7fa83610d7  web/default/src/features/channels/components/channels-table.tsx
e62bc85fdaba4840d801096a92c0fc6358accf32  web/default/src/features/channels/components/drawers/channel-mutate-drawer.tsx
90132419354b5c4cf705fb755e1e489006d6f39a  web/default/src/features/channels/constants.ts
d48df1ec2fbf289c350e9a9caed22b1229f06b56  web/default/src/features/channels/lib/channel-form-errors.ts
8d35b086f5f3c331a43975106fdb08dd933aa0b3  web/default/src/features/channels/lib/channel-form.ts
ba75e91aab3c59aafcde5f26b8da97d13d32d6ba  web/default/src/features/channels/types.ts
8998376601bd60b224d102c73cc026e88342a25f  web/default/src/features/dashboard/api.ts
fcc09a7d6a5808ef7745005512ebafef802eb371  web/default/src/features/dashboard/components/overview/overview-dashboard.tsx
ebb301e4256840684aaabef26a98eb02b21c18b5  web/default/src/features/dashboard/components/overview/summary-cards.tsx
20259bb04ebe569b6a241a4c41230abcb7678c8b  web/default/src/features/dashboard/components/ui/panel-wrapper.tsx
967a6a921b83438c67ab222a01bdada011a49b34  web/default/src/features/dashboard/index.tsx
8275e7331217f8400d4f4a935510aed2f347c3df  web/default/src/features/dashboard/types.ts
6aa2772f2e8362d6afbd18e832aa2530ef49431f  web/default/src/features/home/components/sections/cta.tsx
a712b97b73c60c225bb29036c9bffa8100f8a0b6  web/default/src/features/home/components/sections/features.tsx
198d9c38b7c8381cf3cbeec8d34b17763ca8079b  web/default/src/features/home/components/sections/hero.tsx
dca37b46d570e4010ef4712fe37023e8bdc114d5  web/default/src/features/home/components/sections/how-it-works.tsx
e424f12dacf045d69deb4bf1084dd1a9e7242b9e  web/default/src/features/home/components/sections/stats.tsx
c1fd4aa4325391e25c982916352e463840ad8e60  web/default/src/features/home/index.tsx
a8a0078b6d970624a42f297f914a04952b7741c1  web/default/src/features/keys/components/api-keys-mutate-drawer.tsx
cb425f9670765d2d28d79df7c9a2cfdaebd31134  web/default/src/features/keys/components/api-keys-table.tsx
d309a4200ca536e6163fc9bc779694795dbbd003  web/default/src/features/keys/lib/api-key-form.ts
9c5d0c285537d632bda69f08741e463f43a6896a  web/default/src/features/keys/types.ts
05ed3f88b5488644fbfd818bf3c273f6d51b06c3  web/default/src/features/profile/components/profile-header.tsx
8292691fdebfdb209762d37207a79338bfb4681e  web/default/src/features/profile/components/tabs/notification-tab.tsx
5af1f84682c36895d51cff1fc67581d6ebcdc83d  web/default/src/features/profile/index.tsx
c2b286c2c706df6d28522162060489c2d192f607  web/default/src/features/profile/types.ts
58e363a00d87b4a7c4393d3f8b15514057424a4e  web/default/src/features/system-settings/general/quota-settings-section.tsx
0939b5347205acc19878ad2906b9ab96aaa538ff  web/default/src/features/system-settings/general/system-behavior-section.tsx
4954438b623d59522149afd4988bd1f107cf4cff  web/default/src/features/system-settings/integrations/monitoring-settings-section.tsx
f5b9a0ed174b904d8bba517359ba4d33433c2556  web/default/src/features/system-settings/operations/index.tsx
1605002abbaa034b27a070a1dbda269a1d737e25  web/default/src/features/system-settings/operations/section-registry.tsx
94433139adf7957b4d13cc7d3ea5e6ae95a3cd34  web/default/src/features/system-settings/types.ts
1f8c0d8c88bb4acfbacff0b358e7026f34e9396a  web/default/src/features/usage-logs/api.ts
7d61905c4368404a72edeb9f94f725ae30dc3487  web/default/src/features/usage-logs/components/columns/common-logs-columns.tsx
75fc3d2c589588ecaaeb4c8dc6ee4d7bc402809c  web/default/src/features/usage-logs/components/common-logs-filter-bar.tsx
a5c711019295cfd79eafe5efd9fe464b0bcc7089  web/default/src/features/usage-logs/components/common-logs-stats.tsx
c4cb630ea64073976eb233674b660dfbe6b10ffa  web/default/src/features/usage-logs/components/compact-date-time-range-picker.tsx
26f9ee5f184a81ddd12ff8b498b5f79b1189865a  web/default/src/features/usage-logs/components/dialogs/user-info-dialog.tsx
4a0406b5bbd442233319649e0a8d606ff132874e  web/default/src/features/usage-logs/components/logs-filter-toolbar.tsx
10f91e91f71b75755652e6ab79689f0c856d672d  web/default/src/features/usage-logs/components/usage-logs-mobile-card.tsx
1f1a079940ea4368004340406a0b8beafe9c7671  web/default/src/features/usage-logs/components/usage-logs-table.tsx
0dfbdd247e86f57a50edc5d31f37b145608558f8  web/default/src/features/usage-logs/constants.ts
840dafba7eccdf89ac0e110a59c0aa491fdd2abd  web/default/src/features/usage-logs/index.tsx
8c8b5329ac8c04f7058a13d44de23ea4f754658e  web/default/src/features/usage-logs/lib/columns.ts
a1c01192f24c3452038ff1b27ddb6cf86b736b78  web/default/src/features/usage-logs/lib/filter.ts
13a0e9c86f6380cfdb1775e82539d4a1a8cabe85  web/default/src/features/usage-logs/lib/utils.ts
c3127dfc6b98230a9cff104f6f5e334ba80d25f0  web/default/src/features/usage-logs/section-registry.tsx
a540d810680ad2d91c0e459f37cf83579f6c2d43  web/default/src/features/usage-logs/types.ts
d7d004a0cbe572109bcf064c5ebe3a2f58d4dbb0  web/default/src/features/users/api.ts
efaa39e2ed6f8d6ffb89dd57d254316f4b83a95a  web/default/src/features/users/components/data-table-row-actions.tsx
9befb5f6d3e8033d2a16747821ae7f4fe2c1aa80  web/default/src/features/users/components/users-columns.tsx
37b5f3bfe1fc3824bc86ddaeba1e996f3ff958f2  web/default/src/features/users/components/users-mutate-drawer.tsx
e414a391b52bc5677bbf32eafab433da7c60a8b1  web/default/src/features/users/components/users-table.tsx
4222f25dfcec12358b7496b0ee0b073b7215b130  web/default/src/features/users/index.tsx
76c64f2dab24cc4e815d20684319d494510faee9  web/default/src/features/users/lib/user-form.ts
49404d1d94e58558febdd2cc6dbb957426607b80  web/default/src/features/users/types.ts
85e7fc08655f4e66a12ef00b3aff39d8827231e0  web/default/src/features/wallet/components/dialogs/transfer-dialog.tsx
fdfb1c4d4075b42f83793e48f62e69db173c0dae  web/default/src/features/wallet/components/recharge-form-card.tsx
2692d7921629a6b7b4bb49f7c05d6ad1a20e643c  web/default/src/features/wallet/components/wallet-stats-card.tsx
0498b26fbd5ea1af6a4dc4194f14435903336948  web/default/src/hooks/use-sidebar-config.ts
cff58629cfcaf32e064df92ae86c316929cc1ad2  web/default/src/hooks/use-sidebar-data.ts
42098bdad74d118bd3613209b4fb2d8bab21830f  web/default/src/hooks/use-sidebar-view.ts
b5619acb2c702aea230ce04303b70f593c1a2943  web/default/src/i18n/locales/_reports/_sync-report.json
89735f91cac0a4582ac2e28aab4a084c4107464e  web/default/src/i18n/locales/en.json
90daa3730efc6541cf113ca9635765d956ff5e56  web/default/src/i18n/locales/fr.json
5c7e261af02cbfb734959c8d1ddfc79393bfaa45  web/default/src/i18n/locales/ja.json
db4e4c372a80baaca418a22ab90ee440b47110b1  web/default/src/i18n/locales/ru.json
3408900fa227c41d21793004c82e5c3fd3b66d0c  web/default/src/i18n/locales/vi.json
014ece87a026eb3f995503f6b01035980671f75a  web/default/src/i18n/locales/zh.json
08be063e9ee34b032b5f85cd2a71d9e2abb304eb  web/default/src/i18n/static-keys.ts
a951bdae3e99212e59bdc7647ed78aedd8d0cde1  web/default/src/lib/format.ts
dd6e2991dd7e31e8f239aa0384c5fbedf81151b5  web/default/src/routeTree.gen.ts
828a2aabd0421592eb3b24265bbe5d8302615335  web/default/src/routes/_authenticated/usage-logs/$section.tsx
54f03aa7b20056d7715e8cfa7428c0ff9479d118  web/default/src/styles/index.css
229d2b34f7113cb1d858b84241ca9d801f0c96fe  web/default/src/styles/theme.css
```

## Untracked file list (non-ignored)
```
.env.geo-filter.example
.env.production.example
.env.task-polling.example
.github/workflows/security.yml
.golangci.yml
.omo/run-continuation/ses_10559a563ffe4gMtjmcFOpaBfc.json
Dockerfile.secure
common/crypto_password_migration_test.go
common/log_sanitizer.go
common/secret_validator.go
common/secure_random.go
common/validator.go
controller/channel_status.go
controller/concurrent_status.go
controller/dashboard.go
controller/geo.go
controller/user_group.go
controller/user_session_test.go
debug-menu-issue.md
docs/DDoS安全方案-落地改造清单.md
docs/IP地理位置访问控制-WEB页面提示.md
docs/IP地理位置访问控制-实施报告.md
docs/IP地理位置访问控制-快速部署.md
docs/IP地理位置访问控制方案.md
docs/P0修复执行总结.md
docs/P0修复测试报告.md
docs/P0安全修复说明.md
docs/P0完整修复测试报告.md
docs/P1修复执行总结.md
docs/PackyAPI风格新UI全站整改方案.md
docs/database-backup.md
docs/decision-record-privacy-filter.md
docs/parse_codex.py
docs/parse_sub2api.py
docs/sub2api借鉴建议-完整分析.md
docs/subscription-group-restriction.md
docs/team-100-sub2api.json
docs/兑换码功能说明.md
docs/分析/00-总结报告.md
docs/分析/01-项目整体分析报告.md
docs/分析/02-安全审计报告.md
docs/分析/03-BUG分析报告.md
docs/分析/04-优化建议报告.md
docs/分析/README.md
docs/分组更新问题分析.md
docs/前端实现指南-并发控制.md
docs/双层并发控制-完整实现.md
docs/后续优化建议.md
docs/安全加固方案.md
docs/实时统计仪表板-完整实现.md
docs/密码加密-登录失败排查.md
docs/密码加密实施说明.md
docs/并发与速率限制功能详解.md
docs/当前用户级并发限制说明.md
docs/快速实施指南.md
docs/新UI代码问题分析.md
docs/新UI修正版实现.md
docs/方案3实施文档.md
docs/旧用户密码迁移方案.md
docs/用户并发控制-完整实现总结.md
docs/用户级别倍率设置详解.md
docs/第1阶段优化总结.md
docs/第2阶段优化总结.md
docs/第3阶段优化总结.md
docs/经典UI兑换码功能对比.md
docs/落地实施方案.md
docs/轮询优化-快速参考.md
docs/轮询优化实施报告.md
docs/轮询优化方案.md
docs/轮询策略对比分析-new-api-vs-sub2api.md
docs/需求1-2-代码实现.md
docs/需求1-2-快速指南.md
docs/需求1-2-最终实施方案.md
docs/需求1-2-经典UI实现.md
docs/需求分析与评估报告.md
dto/dashboard.go
home-base-url-card-packy-match.png
home-base-url-card.png
home-base-url-rerank-compact.png
middleware/audit_enhanced.go
middleware/audit_enhanced.go.bak
middleware/concurrent_limit.go
middleware/geo_filter.go
middleware/metrics.go
middleware/rate_limit_profiles.go
middleware/security_headers.go
middleware/session_timeout.go
middleware/validator.go
middleware/validator.go.bak
migrations/add_concurrent_limit.sql
migrations/add_user_concurrent_limit.sql
model/channel_status.go
model/log_filter_test.go
model/user_group.go
model/user_group_migration.go
model/user_search_test.go
notification-dialog-final.png
notification-dialog-fixed.png
notification-dialog-like-reference.png
notification-dialog-radius-10px.png
notification-dialog-reference-final.png
notification-dialog-tabs.png
notification-dialog-target-size.png
packy-console-dashboard.png
packy-console-personal.png
packy-console-token.png
packy-console-topup.png
public-header-fixed-unchanged-scroll.png
public-header-scrolled-flat.png
scripts/backup.sh
scripts/diagnose-password.sh
scripts/restore.sh
scripts/test-password-login.sh
scripts/update_admin_password.go
service/dashboard_service.go
web/classic/src/helpers/password.js
web/default/src/features/channel-status/api.ts
web/default/src/features/channel-status/index.tsx
web/default/src/features/channel-status/types.ts
web/default/src/features/dashboard/components/realtime/realtime-stats-dashboard.tsx
web/default/src/features/users/components/user-details-dialog.tsx
web/default/src/i18n/locales/_reports/ja.untranslated.json
web/default/src/i18n/locales/_reports/ru.untranslated.json
web/default/src/i18n/locales/_reports/zh.untranslated.json
web/default/src/lib/password.ts
web/default/src/routes/_authenticated/channel-status.tsx
web/default/src/routes/_authenticated/realtime-stats.tsx
```
