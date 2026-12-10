# MyGo 1.0 迁移试点

这个目录是把 NuxtUI Go 迁到 MyGo `v1.0.0-beta.8` 的试点，只在 `pilot/mygo-1.0` 分支上。它不是公共 API，也不打算原样合并：目的是在全面迁移之前，先把几个绕不开的设计问题定下来，并用真实代码和测试验证它们。

在这个分支上，`go.mod` 已经升到 `v1.0.0-beta.8`。旧的 `ui` 包无法编译（约 2,200 个错误），所以 `go build ./...`、`task verify`、`task lint:go` 都会失败；能编译、能测试的只有 `icons/` 和 `internal/pilot/`。

## 范围

| 迁移内容 | 文件 | 说明 |
| --- | --- | --- |
| 主题 | `nui/theme.go` | `Tokens` 快照加响应式 `Theme` 句柄，以及 `App` 和 `Themed` |
| 样式层 | `nui/style.go` | `PartStyle`、`Optional`、`resolve` 和 `appearance` 保留；输出从链式方法改成样式属性，交互状态改成状态层 |
| i18n | `nui/i18n.go` | 消息在绑定里生成，语言切换时就地更新 |
| Button | `nui/button.go` | 变体、颜色、尺寸、loading、前后图标、Block、Square、仅图标按钮 |
| Checkbox / Switch | `nui/checkbox.go` | 列表样式、错误状态、描述、指示器在前或在后、滑块动画、RTL、Switch 的 loading |
| Modal | `nui/modal.go` | 标题、描述、关闭按钮、页眉、内容、页脚、`Dismissible`、`Overlay`、`Fullscreen`、动画级别 |
| Demo | `demo/` | 可运行的窗口，带切换暗色、主色、loading、语言的开关 |

有意没做的：
- Button：`Avatar`、`Active*`、ButtonGroup 和 FieldGroup 的继承；
- Checkbox：card 和 table 变体、`Highlight`、`IndicatorHidden`、CheckboxGroup 和 RadioGroup、表单字段的 required；
- Modal：给 Drawer 和 Sidebar 复用的私有选项，以及 `ReturnFocus`（1.0 的对话框会自动把焦点还回去）；
- 主题级的 `ComponentTheme.Slots`；
- 让 `genpalettes` 直接输出 `style.Color`：现在 `palette.go` 是从生成文件派生的副本；`locales/` 也是副本，因为 `go:embed` 不能引用上级目录。

## 三个关键设计决策

### 1. 主题：`Tokens` 快照加响应式 `Theme`

1.0 的视图只运行一次，旧版那种“每帧用 `nui.App(c, config)` 算出一个 `Theme` 值再往下传”的做法不再成立。

- 原来的 `Theme` 值类型改名为 **`Tokens`**，字段不变。
- 新的 **`Theme`** 是一个句柄，内部是 `func() Tokens`。组件接收它，在绑定里用 `Get()` 读取，所以暗色模式切换、配置变化或系统偏好变化时，组件**就地重新样式化，不重建元素**。
- `App(config)` 接受 `AppConfig`、`func() AppConfig` 或 `*ui.Signal[AppConfig]`。它通过 `ui.Watch` 把对应的原生主题设给窗口：系统模式用 `SetThemes(light, dark)`，强制模式用 `SetTheme`。
- 系统当前是否暗色，是在 `App` 里用一个 `Watch` 读出来、写进信号的，**没有放在 memo 里**。原因是 memo 是惰性求值的，可能在 `Themed` 子树里构建元素时第一次运行，这时 `c.Theme()` 返回的是 `Themed` 的主题，结果就错了。
- 应用自己的元素要使用主题颜色时，写 `theme.Style(func(t nui.Tokens) s.Attr { … })`。

### 2. Options：值或函数，用泛型联合类型表达

```go
type ButtonProps interface{ ButtonOptions | func() ButtonOptions }
func Button[L ui.StringValue, P ButtonProps](t Theme, label L, props P) ui.Element
```

- 静态写法和旧版一样：`nui.Button(theme, "Save", nui.ButtonOptions{Variant: nui.Outline})`。
- 需要响应式时，把整个 options 换成函数：`nui.Button(theme, label, func() nui.ButtonOptions { return nui.ButtonOptions{Loading: saving.Get()} })`。组件内部会把这个函数包成 memo，只有它读到的信号变化时才重新求值。
- `label` 和 MyGo 自己的控件一样接受 `ui.StringValue`（字符串、函数、信号、memo）。直接传字符串时还能保留 MyGo 的特性：语言切换时消息会被重新翻译。
- 会改变结构的部分（有没有图标、loading 转圈）用 `ui.DynamicOn` 处理，键是可比较的值，只有键变了才重建那一小块。

考虑过但没有采用的方案：
- **每个字段都改成响应式类型**：所有字段的写法都会变，而且静态写法会很啰嗦。
- **加一个 `Bind func(*Options)` 字段**：可行，但同一个组件的选项会分散在两个地方写。
- **让调用方用 `ui.Dynamic` 包裹**：会重建整棵子树，丢失焦点和输入草稿，违反 AGENTS.md 的要求。

### 3. 样式：`PartStyle` 保留，输出改成样式属性和状态层

- 组件的配方（recipe）按三种状态各求一次值：静止、悬停、键盘焦点。悬停层和焦点层只输出**相对静止状态的差异**，所以悬停和焦点同时成立时能正确叠加；`s.Pressed` 复用悬停层。
- 全局和实例级的 `UI Styles` 覆盖，会在计算差异之前合并进每个状态，所以覆盖值在所有状态下都生效，和旧版语义一致。
- 新增 **`Slots map[Slot]s.Attr`**，替代旧版“每帧拿到 `ui.Element` 再调链式方法”的 `Style func(...)` 回调。调用方可以直接写 1.0 的样式属性，包括状态、过渡和绑定。
- 组件的样式放在 `.Style(s.Dynamic(...))` 里，**不能放进 `BaseStyle`**（原因见下面的“1.0 的坑”）。
- 边框沿用旧版的做法，用内阴影实现（对应 Nuxt 的 `ring-inset`，不占布局空间）。焦点环是外阴影，和边框一起放在同一个阴影列表里。

## API 前后对比

```go
// 迁移前
theme := nui.App(c, config)
nui.Button(c.Key("save"), theme, "Save", nui.ButtonOptions{Loading: app.saving})
nui.Checkbox(c.Key("remember"), theme, &app.remember, nui.CheckboxOptions{Label: "Remember me"})
nui.ModalWithOptions(c.Key("settings"), theme, &app.open, nui.ModalOptions{Title: "Settings",
	Footer: func(c *ui.Context, t nui.Theme) { … }}, func(t nui.Theme) { … })

// 迁移后
theme := nui.App(config) // config 可以是值、函数或信号
nui.Button(theme, "Save", func() nui.ButtonOptions { return nui.ButtonOptions{Loading: saving.Get()} })
nui.Checkbox(theme, remember, nui.CheckboxOptions{Label: "Remember me"}) // remember 是 *ui.Signal[bool]
nui.Modal(theme, open, nui.ModalOptions{Title: "Settings", Footer: func() { … }}, func() { … })
```

## 验证结果

全部在本机用 `CGO_ENABLED=0` 运行：

- `go test ./internal/pilot/...`：15 个测试全部通过；另有 1 个渲染测试 `TestRender` 只在设置了 `NUI_PILOT_RENDER` 时运行。每个 UI 测试结束时都检查 `Untracked()`、`OwnedWrites()`、`StaticEffects()` 为空。
- `go tool mygo vet internal/pilot`：没有报告问题。另外植入了一个“在视图主体里读信号”的错误，确认它能检出。
- `golangci-lint run ./internal/pilot/...`：0 个问题。gofmt 和 goimports 也是干净的。
- `go test -race ./internal/pilot/...`（这一项用 `CGO_ENABLED=1`）：通过。
- 交叉编译 windows/amd64、darwin/arm64、linux/amd64、js/wasm：全部通过。

测试中量到的数据：

| 场景 | 结果 |
| --- | --- |
| 系统切到暗色 | 新建 0 个节点，颜色带 150ms 过渡 |
| 通过信号修改配置（换主色、强制暗色） | 新建 0 个节点 |
| 悬停按钮 | 运行 0 个绑定，完全由状态层处理 |
| 切换 Button 的 loading | 新建 1 个节点（转圈图标）；按钮变为禁用，带 `Busy` 状态 |
| 由应用代码勾选复选框 | 新建 1 个节点（对勾图标），`OnChange` 不触发 |
| 打开开关 | 新建 0 个节点，滑块用 pose 动画移动 |
| `Dismissible: false` 时按 Escape | 对话框不关闭，输入框里的草稿保留，新建 0 个节点 |
| 切换语言、修改标题 | 关闭按钮的无障碍名称和标题就地更新，新建 0 个节点 |
| 与旧版逐像素对比（亮色、暗色、Modal，2 倍缩放） | 每张图只有 118 个像素不同（0.009%），最大通道差 18，集中在开关滑块边缘的抗锯齿 |

渲染对比的做法：`NUI_PILOT_RENDER=<dir> go test ./internal/pilot/demo -run TestRender` 输出新版图片；旧版图片用 main 分支上同样布局的视图、在 MyGo 0.11.1 下渲染。

**没有验证**：原生窗口里的交互。本机没有图形会话，也只有 GTK 3，而 1.0 在 Linux 上需要 GTK 4.14。

## 1.0 的坑（全面迁移时要注意）

1. **`BaseStyle` 必须是常量。** 在里面用 `s.Dynamic` 会 panic（`s.Dynamic in a style that is constant`）。而且连续调用两次 `BaseStyle`，后一次会**替换**前一次，不会合并。所以跟随主题变化的组件样式只能放在 `.Style` 里。
2. **状态样式总是压过普通属性，与先后顺序无关。** 调用方写 `.Style(s.Background(red))`，悬停时仍然会显示组件的悬停色，要覆盖就得同时写 `s.Hover(...)`。这和 Tailwind 的 `hover:` 语义一致，需要在文档里写清楚。
3. **禁用的元素不会进入悬停状态。** 所以不需要旧版那种“禁用时还原悬停样式”的逻辑。
4. **`ui.Animate` 接收的是指针。** 过渡参数要做成包级变量或缓存起来，不能每次新建。
5. **对话框打开后焦点会落在第一个可聚焦元素上**，Modal 里就是页眉的关闭按钮。
6. **拒绝关闭的写法：** 用户点外部或按 Escape 时，对话框会把 `open` 设为 false，应用要在同一批次里把它设回 true，对话框和里面的状态才能原样保留。为了区分“应用自己关闭”和“用户点外部关闭”，Modal 内部加了一个桥接信号 `shown`。
7. **消息必须在绑定里生成。** 在视图主体里拼接的语言相关文本，会在切换语言时导致整个视图重建。
8. **测试的写法要变。**
   - 有颜色过渡时，要先 `tt.Advance` 让过渡跑完再取像素；
   - `HasText` 不包含输入框里的值，要用 `AccessNamed(...).Value`；
   - 1.0 的 `Tester` 时钟从固定时间开始。

## 对全面迁移的启示

- **基础设施可以直接复用。** 主题、样式层、i18n 这几块合计约 900 行，后续每个组件都建立在它们之上。
- **组件层面的工作模式已经固定。** 每个组件大致是这几步：
  1. 把配方改成按状态求值；
  2. 把绑定的指针换成信号；
  3. 结构变化改用 `Show` 或 `DynamicOn`；
  4. 去掉 `ui.Local` 和 `Handle`；
  5. 补上带 `clean()` 检查的测试。
- **有些部分会明显变简单。** 例如旧版 Modal 约 100 行逐帧手写的弹出动画（`popIn` 加 `ui.Local` 状态），在 1.0 里变成几行 `s.Enter`/`s.Exit` 加 `ui.Animate`；旧版 Slideover 的逐帧过渡也可以这样替换。
- **最难的部分还没碰到**：Select、Listbox、Table、Tree、CommandPalette 这类有虚拟列表、键盘导航和复杂状态的组件。1.0 的 `ui.List`、`ui.Table`、`ui.Tree` 改成直接接收数据和键函数，那些组件的 State 类型需要重新设计。建议下一轮试点挑其中一个。

## 需要你拍板的问题

1. Options 用“值或函数”的泛型联合类型（上面的决策 2），可以吗？它会影响 `internal/cmd/genshowcase` 和 `genskill` 对函数签名的解析，那两个生成器需要适配。
2. `PartStyle` / `UI Styles` 和新的 `Slots`（`s.Attr`）是两套都保留，还是只保留 `Slots`？反正这次 API 会整体不兼容，只保留 `Slots` 更简单、能力也更强；但全局主题覆盖（`ComponentTheme.UI`）需要找替代方案。
3. 旧的 `Theme` 值类型改名为 `Tokens`、`Theme` 改为响应式句柄：应用里直接读 `theme.Muted` 的代码要改成 `theme.Style(...)` 或 `theme.Get().Muted`。这个命名可以接受吗？
4. MyGo 还在 beta 阶段（两天发了 8 个 tag），什么时候开始全面迁移？
