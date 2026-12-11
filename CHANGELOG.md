## v0.2.0 (2026-12-11)

### 🚀 Features

- Record Rex session history for the picker by @fullerzz ([7cfeded](https://github.com/fullerzz/rex-plugin-sesh/commit/7cfededad3d7d6856ba80b57ef6cb3b887a8c22c))

- Return to the previous Rex session by @fullerzz ([815b349](https://github.com/fullerzz/rex-plugin-sesh/commit/815b3490374def640d86af69c318d45748282e0c))

- Show a spinner while the picker resolves remote hosts by @fullerzz ([dad1ae4](https://github.com/fullerzz/rex-plugin-sesh/commit/dad1ae4948b9155377bdb8735b4a7d91b607f8a1))

- Add native Windows support by @fullerzz ([73f810e](https://github.com/fullerzz/rex-plugin-sesh/commit/73f810eac4efeef3c2f08537b46e3300ecfebc5d))

- Install the local rex-sesh checkout with just update by @fullerzz ([9aef6b5](https://github.com/fullerzz/rex-plugin-sesh/commit/9aef6b584644234058f1050de28b3e233fdde576))

- feat: rank open sessions above zoxide entries in path searches by @fullerzz in [#14](https://github.com/fullerzz/rex-plugin-sesh/pull/14) ([2c2ac8c](https://github.com/fullerzz/rex-plugin-sesh/commit/2c2ac8c4cbb72c24b71b29cca113449d89377448))

- feat: make the picker settings key configurable and clickable by @fullerzz in [#15](https://github.com/fullerzz/rex-plugin-sesh/pull/15) ([0c4cbc0](https://github.com/fullerzz/rex-plugin-sesh/commit/0c4cbc0d581c768bb867c837f4441779f636d9cb))

- feat(picker): open with a launch animation by @fullerzz in [#17](https://github.com/fullerzz/rex-plugin-sesh/pull/17) ([a8debdb](https://github.com/fullerzz/rex-plugin-sesh/commit/a8debdb03943323348fb24533af05cd52ac7fbcf))

- feat(settings): render the settings editor as a bloom form by @fullerzz in [#24](https://github.com/fullerzz/rex-plugin-sesh/pull/24) ([fe69583](https://github.com/fullerzz/rex-plugin-sesh/commit/fe69583c4e63f270e01aa4a487c6aedfe35b5128))

- feat: ship a portable Rex Lua module for Baxter by @fullerzz in [#26](https://github.com/fullerzz/rex-plugin-sesh/pull/26) ([63bcd01](https://github.com/fullerzz/rex-plugin-sesh/commit/63bcd012a4eb03d8ce2a9a37018adae17ddedaff))



### 🐛 Bug Fixes

- Isolate Rex client history and honor recent picker order by @fullerzz ([18d0b2a](https://github.com/fullerzz/rex-plugin-sesh/commit/18d0b2a0c911a4f6937854e1249ee6bda9bf8ad5))

- Preserve Rex client selectors and verified opener IDs by @fullerzz ([5914655](https://github.com/fullerzz/rex-plugin-sesh/commit/591465531f995b491208aae9f769564411a848df))

- Pin session switches to the resolved Rex client by @fullerzz ([3c94fe9](https://github.com/fullerzz/rex-plugin-sesh/commit/3c94fe97bf40bcbda9db97b4569c604c20b77d3e))

- Return to the previous session across hosts and concurrent switches by @fullerzz ([33b20de](https://github.com/fullerzz/rex-plugin-sesh/commit/33b20de35d3288f642b23e161276130fa4704bb1))

- Capture last-session context before launching the command by @fullerzz ([220b49d](https://github.com/fullerzz/rex-plugin-sesh/commit/220b49d675af70dee656ff5c7e937271aa4158f7))

- Keep remote discovery visible across picker layouts by @fullerzz ([ba6d872](https://github.com/fullerzz/rex-plugin-sesh/commit/ba6d87281de633321ce09f1d4d8f8d502d626d61))

- Reuse local discovery inputs and preserve pending searches by @fullerzz ([1873df4](https://github.com/fullerzz/rex-plugin-sesh/commit/1873df43f631a569d10a9ebb53f32f5fb687f023))

- Address Windows review findings by @fullerzz ([bc8abfe](https://github.com/fullerzz/rex-plugin-sesh/commit/bc8abfe3ad868da06ffd02ccb299bf8d6685d99c))

- Recheck migration sources during Windows replace retries by @fullerzz ([7b020ab](https://github.com/fullerzz/rex-plugin-sesh/commit/7b020ab6bd2c2fc8d4db421c6d554a6ca2fbeec4))

- Verify the installed Rex actions and preserve the active init by @fullerzz ([bec3da3](https://github.com/fullerzz/rex-plugin-sesh/commit/bec3da38bf04f29f457ec91cff673b2e76a6ffec))

- Verify Rex runs the generated action definitions by @fullerzz ([f625e92](https://github.com/fullerzz/rex-plugin-sesh/commit/f625e928642bc69f8de58462975a4558338e2c33))

- Keep the current session row in place under the smear trail by @fullerzz ([e74e645](https://github.com/fullerzz/rex-plugin-sesh/commit/e74e645f2acebe1494bad9a78195675ec71f347f))

- Ask a host for sessions only when the last-session search reaches it by @fullerzz ([b1a4a72](https://github.com/fullerzz/rex-plugin-sesh/commit/b1a4a7278b217b322c12c6c0544617dfd542f5a8))

- Ask hosts before taking the last-session switch lock by @fullerzz ([4ff9f8b](https://github.com/fullerzz/rex-plugin-sesh/commit/4ff9f8bc7ec89becf6f1e907267134435b39759c))

- Ask the hosts the last-session search can reach in parallel by @fullerzz ([806d613](https://github.com/fullerzz/rex-plugin-sesh/commit/806d6131057389449750fdd1f2e21593167dfb9f))

- Search the current history before the last-session lock by @fullerzz ([afe860c](https://github.com/fullerzz/rex-plugin-sesh/commit/afe860c13293839e65ca5022fac56b79a3982631))



### 🛬 Dependency Updates

- fix(go-deps): update module bloomfx.dev/bloom to v0.0.0-alpha.18 by @renovate[bot] in [#20](https://github.com/fullerzz/rex-plugin-sesh/pull/20) ([ce7f4a8](https://github.com/fullerzz/rex-plugin-sesh/commit/ce7f4a8157039344c5ca1e9df06221c651a83b22))

- ci(ci-deps): update ci dependencies by @renovate[bot] in [#19](https://github.com/fullerzz/rex-plugin-sesh/pull/19) ([ed72696](https://github.com/fullerzz/rex-plugin-sesh/commit/ed72696e50ac27fe23144aa893b34b1ac68a88ca))

- fix(go-deps): update github.com/charmbracelet/ultraviolet digest to 39a2990 by @renovate[bot] in [#22](https://github.com/fullerzz/rex-plugin-sesh/pull/22) ([aa01d97](https://github.com/fullerzz/rex-plugin-sesh/commit/aa01d974dfeb29973b5b0a9383eb6338cf3285bd))

- chore(deps): update mise tools by @renovate[bot] in [#21](https://github.com/fullerzz/rex-plugin-sesh/pull/21) ([863daa9](https://github.com/fullerzz/rex-plugin-sesh/commit/863daa989f92de7507959cfc1e0b80c125c687a1))

- fix(go-deps): update module golang.org/x/sys to v0.51.0 by @renovate[bot] in [#27](https://github.com/fullerzz/rex-plugin-sesh/pull/27) ([ef4064b](https://github.com/fullerzz/rex-plugin-sesh/commit/ef4064b1ce2fc6f396d72833f38dc9e3cb7ab8ca))



### 💼 Other

- feat: record Rex session history for the picker by @fullerzz in [#4](https://github.com/fullerzz/rex-plugin-sesh/pull/4) ([5cfc08e](https://github.com/fullerzz/rex-plugin-sesh/commit/5cfc08e3826780e9c4bf9fb8990fc5408489469e))

- feat: return to the previous Rex session by @fullerzz in [#5](https://github.com/fullerzz/rex-plugin-sesh/pull/5) ([068a344](https://github.com/fullerzz/rex-plugin-sesh/commit/068a344fa0822c387365a3b63ea0fa6abd1eae3b))

- Render local picker rows while remote hosts resolve by @fullerzz in [#7](https://github.com/fullerzz/rex-plugin-sesh/pull/7) ([b77712c](https://github.com/fullerzz/rex-plugin-sesh/commit/b77712c353e26ae20ca141bac7071e44659900b0))

- feat: add native Windows support by @fullerzz in [#8](https://github.com/fullerzz/rex-plugin-sesh/pull/8) ([016d78e](https://github.com/fullerzz/rex-plugin-sesh/commit/016d78e58000addfbf27716f5b578c35156934d3))

- test: prove recent picker order from recorded visits by @fullerzz in [#9](https://github.com/fullerzz/rex-plugin-sesh/pull/9) ([3e208a8](https://github.com/fullerzz/rex-plugin-sesh/commit/3e208a8537f4a0ed26c067031d695c74a15f4121))

- feat: install the local rex-sesh checkout with just update by @fullerzz in [#10](https://github.com/fullerzz/rex-plugin-sesh/pull/10) ([04c7a4f](https://github.com/fullerzz/rex-plugin-sesh/commit/04c7a4fb30ed7fd3044c260c2ac52ccb0e7b64b0))

- fix: keep the current session row in place under the smear trail by @fullerzz in [#11](https://github.com/fullerzz/rex-plugin-sesh/pull/11) ([eb0c166](https://github.com/fullerzz/rex-plugin-sesh/commit/eb0c166fbe11630c6c3cbbddf9fe5e86cc8a96a9))

- fix: ask a host for sessions only when the last-session search reaches it by @fullerzz in [#12](https://github.com/fullerzz/rex-plugin-sesh/pull/12) ([33871f2](https://github.com/fullerzz/rex-plugin-sesh/commit/33871f215ad81d25bddb06b7651a9913454671f5))



### 📚 Documentation

- Record the v0.1.0 release by @fullerzz ([39e4864](https://github.com/fullerzz/rex-plugin-sesh/commit/39e486488b6b6e9207971cec887681fca61befa9))

- Use T-Rex logo and favicon by @fullerzz ([3518437](https://github.com/fullerzz/rex-plugin-sesh/commit/3518437dd15fbb2996e4374d2a8aeccd6d4d6761))

- Use a deep orange palette for the Rex wiki by @fullerzz ([f0f9f24](https://github.com/fullerzz/rex-plugin-sesh/commit/f0f9f24a87770b671fb99b19299c1d1a9e1915de))



### ⚡ Performance

- Render local picker rows before remote discovery by @fullerzz ([bfdd6fa](https://github.com/fullerzz/rex-plugin-sesh/commit/bfdd6fabb115ad9573482e0d021191bfe03e7f90))



### 🧪 Testing

- Add a Rex picker verification skill by @fullerzz ([59f1c04](https://github.com/fullerzz/rex-plugin-sesh/commit/59f1c044fb113016d812464a1e72166b23afda8c))

- Cover deferred discovery boundaries and share reload logic by @fullerzz ([eb4899d](https://github.com/fullerzz/rex-plugin-sesh/commit/eb4899d605af6a89fb54284669a507d0c6006d67))

- Expect WaitDelay when a Windows background preview keeps the pipes by @fullerzz ([ea76c1f](https://github.com/fullerzz/rex-plugin-sesh/commit/ea76c1f84f863d82b4d3e28177a5fba2f247bbe3))

- Edit the import between the first check and rename by @fullerzz ([2aaebf8](https://github.com/fullerzz/rex-plugin-sesh/commit/2aaebf84bca5d76e4e8aa1a6b87bc418430b846f))

- Prove recent picker order from recorded visits by @fullerzz ([0f0b296](https://github.com/fullerzz/rex-plugin-sesh/commit/0f0b296e8789993c225be88ec8245ad1d0643b06))

- Fail cleanly when the fzf picker shows no rows by @fullerzz ([32fa9fd](https://github.com/fullerzz/rex-plugin-sesh/commit/32fa9fd98d1c69607980eb1ea9cce4764c88642f))

- Catch truncated or missed visits in the recent order by @fullerzz ([f0ab473](https://github.com/fullerzz/rex-plugin-sesh/commit/f0ab4732e6444c59ba7e3220365778e92dcb44b0))

- Assert the smear trail covers the current session's marker by @fullerzz ([5102335](https://github.com/fullerzz/rex-plugin-sesh/commit/510233525e6c1045440e333505554a610caeb7a0))

- test: give the concurrent history test its own lock wait by @fullerzz in [#28](https://github.com/fullerzz/rex-plugin-sesh/pull/28) ([af456c4](https://github.com/fullerzz/rex-plugin-sesh/commit/af456c445582b0e209751454baa23ecb57c92c79))



### ⚙️ Miscellaneous Tasks

- Remove PLAN.md by @fullerzz ([e73e80b](https://github.com/fullerzz/rex-plugin-sesh/commit/e73e80b54881660c5fb3f67e04cb9b520bc7001f))



### 🎡 Continuous Integration

- Publish the docs site to GitHub Pages by @fullerzz ([fec966a](https://github.com/fullerzz/rex-plugin-sesh/commit/fec966a6ee30c43ec6f027943f6cc16417f23380))

- ci(release): attest release binaries and attach the Sigstore bundle by @fullerzz in [#29](https://github.com/fullerzz/rex-plugin-sesh/pull/29) ([51994bf](https://github.com/fullerzz/rex-plugin-sesh/commit/51994bf6819f6d795f5b79ec64433267f60c6fc8))



## v0.1.0 (2026-11-27)

### 🚀 Features

- List Rex sessions through the rex CLI by @fullerzz ([8ba5f48](https://github.com/fullerzz/rex-plugin-sesh/commit/8ba5f4807f3035459e25dfb3b3cafdc1e94a40d2))

- Make the picker list Rex sessions only by @fullerzz ([9cb97b3](https://github.com/fullerzz/rex-plugin-sesh/commit/9cb97b33853c6aa93b78c794812feb2e1c8428a6))

- Switch the Rex app to the chosen session by @fullerzz ([d20684f](https://github.com/fullerzz/rex-plugin-sesh/commit/d20684f0006064922284a192babd7be899b8b930))

- Add the Rex picker action and its setup by @fullerzz ([e70ed6c](https://github.com/fullerzz/rex-plugin-sesh/commit/e70ed6ceeaab720f4b7b680020eaf8efc2418de5))

- Show live panes and agent status in the picker by @fullerzz ([c1aed6c](https://github.com/fullerzz/rex-plugin-sesh/commit/c1aed6cf239dcae1be6bd22cc25d902e6269ab98))

- Open zoxide directories as Rex sessions from the picker by @fullerzz ([d2ed610](https://github.com/fullerzz/rex-plugin-sesh/commit/d2ed61044a1fe6d04f6af4352a1789b9208a9478))

- List and switch sessions on every Rex host by @fullerzz ([d948d4f](https://github.com/fullerzz/rex-plugin-sesh/commit/d948d4f306562f724fe83aaa39341177946a5736))

- Run the host's own rex-sesh when the picker opens on another host by @fullerzz ([0bad985](https://github.com/fullerzz/rex-plugin-sesh/commit/0bad985962628a2d3b4748f09440a7a1bb78844d))



### 🐛 Bug Fixes

- Explain when the picker can't start on the session's host by @fullerzz ([76ec4fe](https://github.com/fullerzz/rex-plugin-sesh/commit/76ec4fe156100e5e1d95b9bc71670d5988debe33))

- List every zoxide directory, naming clashes by their parents by @fullerzz ([d0e29f5](https://github.com/fullerzz/rex-plugin-sesh/commit/d0e29f55c7e621c049100f95fcc338a38db1cee1))

- Drop the last Herdr wording from the picker and config by @fullerzz ([e9e72b6](https://github.com/fullerzz/rex-plugin-sesh/commit/e9e72b626c58ce7815f76144290a6b85c0f548e8))

- Let an open session replace a directory listed before it by @fullerzz ([14b1691](https://github.com/fullerzz/rex-plugin-sesh/commit/14b16917e1659db64fe4bb9433215a013d1e5cff))



### 🚜 Refactor

- [BREAKING] Strip the Herdr integration from the Rex fork by @fullerzz ([e5d8aeb](https://github.com/fullerzz/rex-plugin-sesh/commit/e5d8aeb9e5f829ce26bd79a19a56f9a9049497b1))

- [BREAKING] Rename WorkspaceID to SessionID by @fullerzz ([2fc2b23](https://github.com/fullerzz/rex-plugin-sesh/commit/2fc2b23a8123f81532a9ce8dd537ff320428cb2f))



### 📚 Documentation

- Record the milestone 5 key press and the host decision by @fullerzz ([0a84e66](https://github.com/fullerzz/rex-plugin-sesh/commit/0a84e6659038ceab243eda68ee53dbdd171e27e4))

- Record the picker on other hosts and how to install it there by @fullerzz ([27933aa](https://github.com/fullerzz/rex-plugin-sesh/commit/27933aabe9dd220387cd29008f6d08e505761353))

- Record the host picker check and the rex-homelab skip by @fullerzz ([3de047e](https://github.com/fullerzz/rex-plugin-sesh/commit/3de047e401580151b29845593d086fa087ed95bd))

- Rewrite the docs site for Rex by @fullerzz ([ef9b00c](https://github.com/fullerzz/rex-plugin-sesh/commit/ef9b00cc08f4010080df13b2f26e109a59e0e411))

- Record the docs and release tooling milestone by @fullerzz ([14c66ae](https://github.com/fullerzz/rex-plugin-sesh/commit/14c66ae3ec8dc5b2ba358e95d0bb8a2fb962edf3))



### 🎡 Continuous Integration

- Skip the release-ref test until release tooling is rewritten by @fullerzz ([7bee6a1](https://github.com/fullerzz/rex-plugin-sesh/commit/7bee6a175b8d14daedac5258fea033d917c5c92f))

- Build the docs on each push without publishing them by @fullerzz ([f92b858](https://github.com/fullerzz/rex-plugin-sesh/commit/f92b8584e70bb8dca039d806d699ba0c36bb6036))

- Make the release tooling ship rex-sesh from git tags by @fullerzz ([875b4a6](https://github.com/fullerzz/rex-plugin-sesh/commit/875b4a6f82bce88b06ab3c00a2abdcb79eceb637))



