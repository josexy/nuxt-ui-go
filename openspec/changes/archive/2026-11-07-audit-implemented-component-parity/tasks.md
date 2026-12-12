# Tasks

本清单记录 apply 的实施与验收进度。任务只有在对应行为、文档和必要验证全部完成后才勾选。

每个组件任务均须满足共同完成条件：完成该项双向字段表和事件/部件映射；逐条判定并处理差异；修正适用的代码问题；同步 Gallery、website 参数与预览、双语说明和复制程序；运行相关回归并验证该项要求的实际显示与交互；在 `docs/parity/<slug>.md` 写明证据和结论。无须修改代码或展示时记录理由；缺少必要验证时保留未完成。每项按顺序处理，不用同组抽查代替逐项完成。

2026-11-05 验证范围调整：按用户要求停止官网与本地网站的浏览器验证。继续核对官网参数资料与固定源码，通过 Go 预览回归、渲染检查和原生 Gallery 验证适用行为；网站检查、构建和展示同步继续执行。未执行的浏览器步骤不再作为完成条件，已有观察仅按实际覆盖范围保留。

各组的测试、文档和展示随对应任务完成，不推迟到最终整体验证。对同一批次运行一次 `task lint:go`、`task verify`、`task website:check`、`task website:build`；最后一组只检查整体一致性及尚未执行的集成检查。

按用户 2026-11-06 的调整，减少新测试编写，优先复用现有回归；必要新增用例只覆盖已确认缺陷。逐个复查后可将相关组件合并开发和验证，代码、展示及文档完成后统一执行 goimports。

## 1. 固定证据与正式记录

- [x] 1.1 核对实施开始时的 Go 工作区、MyGo 版本、上游发布提交与补充快照，复用已抓取的 73 份官网资料；在正式索引记录版本、日期、源码/官网差异及浏览器可用性，以提交标识和资料完整性检查验收，不重新泛化调查范围。
- [x] 1.2 建立 `docs/parity/README.md` 和逐组件记录格式，从现有 catalog 生成或核对 73 个入口；验证集合与 design 清单一致、无遗漏和重复，并纳入 CheckboxTri、RangeSlider、SelectMultiple、InputDateRange、SearchSelect、Theme 辅助入口及 ToastViewport。
- [x] 1.3 将 F01–F07 的源码依据、预期结果和初始状态写入对应记录；验证每条结论能够定位到 Go 实现、固定发布源码和官网资料，未完成交互的项目仍标为待验证。

## 2. 参数适用性与展示基础

- [x] 2.1 在 showcase 的具体组件绑定层补充字段适用性，处理 F04–F06；保留共享公共类型及现有配置兼容，验证 Checkbox/Switch 的 Loading 说明、RadioGroup/CheckboxGroup 的 Max 说明不会串用，原生扩展仍可配置。
- [x] 2.2 同步 API 表、字段提示和中英文说明，复用已有 Hint/When/Choices；补充针对已确认问题的语义断言，验证有效参数产生约定结果，不适用字段有明确提示，复制程序和预览一致；运行相关 showcase/生成器测试并完成本批网站检查和构建。

参数说明和选择控件批次已按调整后的验收范围完成。相关 Go 回归、API 表生成、lint、verify、网站检查/构建，以及 Windows 原生交互均通过，详细证据见 docs/parity/。

## 3. 选择控件逐项复查与修复

- [x] 3.1 `checkbox`（Checkbox / CheckboxTri）：完成 F01、F02，补充部分选中图标与隐藏指示器标签图标；逐字段核对 required/受控值/图标/样式/事件，按共同完成条件同步；验证三态、无文字图标、无默认补图、鼠标/Space/字段激活、禁用、焦点及回调各一次，保存 Go 渲染和 Gallery 交互证据。
- [x] 3.2 `switch`（Switch）：核对加载、图标、轨道、Highlight 及共享扩展参数，处理适用差异并同步展示；验证加载时鼠标/键盘/标签均不能切换、解除加载后恢复，RTL 滑块方向和通知次数正确。
- [x] 3.3 `checkbox-group`（CheckboxGroup）：完成 F03 的项目图标，核对组图标/legend/loop/Max 与有效默认值；同步两处展示和旧限制说明，验证 Max=0、达限仍可聚焦、取消后可新增、图标跟随稳定值重排、表格边框和横纵布局。
- [x] 3.4 `radio-group`（RadioGroup）：完成 F03 的隐藏项目图标，核对 legend/loop 和 Max 不适用说明；同步两处展示，验证普通圆点不被项目图标替换、方向键与禁用跳过、单选值和焦点在重排/布局切换后保持。

## 4. 主题与基础组件逐项复查

- [x] 4.1 `app`（App）：完成 AppConfig 与上游 provider 参数对应及共同完成条件；验证多窗口主题/语言/方向隔离、Tooltip/Toast 的配置入口，并明确 portal/nonce 等 Web 参数边界。
- [x] 4.2 `theme`（Theme）：完成主题、Optional、Window/Themed 与上游 props/ui 对应及共同完成条件；验证全局/局部/实例覆盖、未设置与 false/0、局部作用域恢复、文字缩放和减少动态效果。
- [x] 4.3 `container`（Container）：核对宽度与边距默认值并完成共同完成条件；验证 MaxWidth、Padding=0、窄窗口和嵌套容器的可见边界。
- [x] 4.4 `main`（Main）：核对主内容区语义和样式入口并完成共同完成条件；验证头尾布局中剩余空间分配及高度不足时的实际显示。
- [x] 4.5 `icon`（Icon）：核对 SVG/尺寸/颜色与上游 name/mode/customize 的对应并完成共同完成条件；验证显式尺寸、主题色覆盖、图标名称和装饰图标语义。
- [x] 4.6 `button`（Button）：核对样式、激活、加载、图标、布局及链接/自动加载能力并完成共同完成条件；验证鼠标和键盘动作一次、加载禁用、纯图标名称和方形/整行尺寸。
- [x] 4.7 `link`（Link）：核对 URL、激活、禁用与路由参数的对应并完成共同完成条件；验证键盘激活、禁用不打开、焦点外观及外部 URL 行为。
- [x] 4.8 `badge`（Badge）：核对有效样式、Square、图标和 avatar 内容映射并完成共同完成条件；验证各尺寸、文字截断及 FieldGroup 中的继承布局。
- [x] 4.9 `card`（Card）：核对标题、描述、Header/Footer、内容优先级和样式并完成共同完成条件；验证空部件不留多余间距、长内容及自定义页头页脚。
- [x] 4.10 `alert`（Alert）：核对方向、图标、动作和关闭配置并完成共同完成条件；验证关闭回调一次、默认方向、长中文换行和窄屏动作布局。
- [x] 4.11 `avatar`（Avatar）：核对图片/文字/图标回退、Alt、chip 和颜色尺寸并完成共同完成条件；验证无图片与显式文字的实际显示及可访问名称。
- [x] 4.12 `avatar-group`（AvatarGroup）：核对 Max、重叠、继承和稳定 ID 并完成共同完成条件；验证 Max 未设置/0、超额人数、重排顺序及色彩/尺寸覆盖。
- [x] 4.13 `chip`（Chip）：核对 show/Hidden、standalone、位置和 Inset 并完成共同完成条件；验证空内容独立显示、四角位置、RTL 和隐藏后主体不变。
- [x] 4.14 `separator`（Separator）：核对方向、线型、颜色、尺寸及各内容入口并完成共同完成条件；验证内容优先级、三种位置、横纵布局及装饰语义。
- [x] 4.15 `kbd`（Kbd）：核对平台键名、颜色、样式和尺寸并完成共同完成条件；验证多键组合、平台符号、普通键回退和非交互行为。
- [x] 4.16 `skeleton`（Skeleton）：核对宽高与动画扩展并完成共同完成条件；验证显式 0、父级约束、深浅主题和减少动态效果后的静态显示。
- [x] 4.17 `progress`（Progress）：核对数值/Max/未知进度、status/animation/值说明并完成共同完成条件；验证边界截断、横纵反向、无效数值处置和辅助技术值。
- [x] 4.18 `progress-group`（ProgressGroup）：核对分段、Max、status、图例与方向并完成共同完成条件；验证累计超过 Max、空段、未用空间和纵向比例。
- [x] 4.19 `empty`（Empty）：核对图标/avatar、加载、样式、Actions/Footer 并完成共同完成条件；验证加载与非加载布局、空内容及自定义动作可操作。
- [x] 4.20 `user`（User）：核对 avatar/chip、方向、激活与导航职责并完成共同完成条件；验证无头像默认布局、长名称、禁用和键盘激活。

## 5. 其余输入与选择组件逐项复查

- [x] 5.1 `input`（Input）：核对输入类型、有效样式、长度、图标/加载和事件并完成共同完成条件；验证受控输入、清空、只读、密码、提交次数、焦点保留和已知 IME 取消边界。
- [x] 5.2 `textarea`（Textarea）：核对嵌入 InputOptions 的有效字段、Rows/MaxRows/AutoResize 并完成共同完成条件；验证换行、增长上限、滚动、只读和变更/提交行为。
- [x] 5.3 `form-field`（FormField）：核对标签、描述、错误、Required、校验和方向并完成共同完成条件；验证标签定位首个控件、禁用继承、错误聚焦、必填标记与实际校验职责。
- [x] 5.4 `field-group`（FieldGroup）：核对方向、尺寸、禁用及主题覆盖并完成共同完成条件；验证横纵拼接、RTL 圆角、嵌套字段及切换方向后的焦点保留。
- [x] 5.5 `slider`（Slider / RangeSlider）：核对单值/范围、默认边界、步长、间隔、Tooltip 与事件并完成共同完成条件；验证拖拽/键盘、纵向/RTL/Inverted、最小间隔、OnChange/OnCommit 次数。
- [x] 5.6 `select`（Select / SelectMultiple）：核对单多选、空值、显示图标/加载、高亮和打开状态并完成共同完成条件；验证键盘选择、禁用项、长列表、动态重排、受控值与关闭焦点。
- [x] 5.7 `input-menu`（InputMenu / SearchSelect）：核对编辑/选择模式、多选、过滤、创建、重置策略和事件并完成共同完成条件；验证草稿保留、外部过滤、清空/只读、创建位置和选择回调。
- [x] 5.8 `popover`（Popover）：核对点击/悬停模式、延时、定位和关闭策略并完成共同完成条件；验证屏幕边界、嵌套弹层、受控开关、外部点击和焦点恢复。
- [x] 5.9 `scroll-area`（ScrollArea）：核对方向、滚动条、状态和虚拟化/阴影对应并完成共同完成条件；验证横纵/双向滚动、嵌套事件消费和重建后的滚动位置。

## 6. 弹层与导航组件逐项复查

- [x] 6.1 `tooltip`（Tooltip）：核对延时、打开状态、键盘、禁用、Kbds 与内容范围并完成共同完成条件；验证悬停/焦点触发、离开关闭、最大宽度和边界位置。
- [x] 6.2 `modal`（Modal / ModalWithOptions）：核对 overlay、关闭、全屏、滚动和挂载策略并完成共同完成条件；验证显式 false、Escape/外部点击、关闭通知一次、嵌套选择及返回焦点。
- [x] 6.3 `slideover`（Slideover）：核对四边、Extent、inset 和继承选项并完成共同完成条件；验证进入/退出动画、窄窗口约束、关闭策略与焦点恢复。
- [x] 6.4 `toast`（Toast / ToastViewport / CloseToast）：核对 Toast 与 Toaster 的配置映射并完成共同完成条件；验证计时/排队/暂停、动作、手动关闭、进度条和中英文现有通知更新。
- [x] 6.5 `dropdown-menu`（DropdownMenu）：核对菜单尺寸、项目种类、图标、过滤、子级和状态并完成共同完成条件；验证键盘打开/导航、禁用跳过、选择一次与关闭恢复焦点。
- [x] 6.6 `context-menu`（ContextMenu）：核对右键/键盘/触屏适用参数并完成共同完成条件；验证指针位置、边界、子菜单、禁用和取消后焦点。
- [x] 6.7 `tabs`（Tabs）：核对样式、方向、手动激活、内容与挂载并完成共同完成条件；验证重排/删除、禁用、方向键、KeepMounted 的草稿与焦点行为。
- [x] 6.8 `collapsible`（Collapsible）：核对受控打开、禁用和挂载策略并完成共同完成条件；验证关闭重开、无输入重建不通知及内部状态的约定。
- [x] 6.9 `accordion`（Accordion）：核对单多展开、Collapsible、KeepMounted 和图标并完成共同完成条件；验证键盘导航、禁止全关、动态项目身份与展开通知。
- [x] 6.10 `breadcrumb`（Breadcrumb）：核对分隔图标、颜色、当前项、禁用与 MaxItems 扩展并完成共同完成条件；验证截断、项目图标、RTL 和导航结果。
- [x] 6.11 `pagination`（Pagination）：核对页码、边缘/控制按钮、SiblingCount 与活动样式并完成共同完成条件；验证首末页、总数缩减、显式 0、禁用和回调次数。
- [x] 6.12 `stepper`（Stepper）：核对默认 Linear、可选步骤、状态和方向并完成共同完成条件；验证禁止跨步、CanSelect、受控更新、键盘及连接线布局。
- [x] 6.13 `timeline`（Timeline）：核对当前项目、反转、方向和 select 并完成共同完成条件；验证 CurrentID 优先级、首尾连接线、图标与点击结果。
- [x] 6.14 `banner`（Banner）：核对关闭、动作、链接与持久化职责并完成共同完成条件；验证开关状态、关闭一次、单行和窄屏布局。
- [x] 6.15 `error`（ErrorView）：核对状态、标题、清除/重定向与重试对应并完成共同完成条件；验证自定义 Actions 和默认重试结果，说明 Nuxt 错误状态的原生边界。

## 7. 表单与数据组件逐项复查

- [x] 7.1 `form`（Form）：核对字段注册、校验触发、提交、嵌套和异步接口并完成共同完成条件；验证错误聚焦、隐藏字段、重复提交阻止、取消及过期结果拒绝。
- [x] 7.2 `input-number`（InputNumber）：核对空值、范围、步长、方向、按钮和格式/滚轮能力并完成共同完成条件；验证非法草稿、精度、边界按钮、只读及回调次数。
- [x] 7.3 `input-tags`（InputTags）：核对分隔符、添加策略、重复/长度/数量和事件并完成共同完成条件；验证粘贴、Tab/失焦、删除、只读、焦点和标签变化次数。
- [x] 7.4 `pin-input`（PinInput）：核对长度、数字/文本、Mask、分隔和事件并完成共同完成条件；验证粘贴、删除/选择、动态长度、只读、完成回调及单编辑器原生差异。
- [x] 7.5 `input-rating`（InputRating）：核对 length/Max、step、Hoverable、Clearable 和图标并完成共同完成条件；验证悬停默认、重复点击清空、只读、方向键/RTL 和焦点角色差异。
- [x] 7.6 `listbox`（Listbox）：核对选择模型、循环、高亮、方向、外观和过滤并完成共同完成条件；验证单多选、禁用跳过、重排、长列表和按稳定 ID 保留状态。
- [x] 7.7 `select-menu`（SelectMenu）：核对搜索、创建、加载/错误、清空和图标入口并完成共同完成条件；验证搜索重置、外部过滤、过期结果、键盘选择、关闭焦点及复制配置。
- [x] 7.8 `calendar`（Calendar）：核对单日期/范围、只读、边界、周起始、外观/多月/视图控制并逐条处理；完成共同完成条件，验证跨月/闰日/禁用日期、反向范围、受控月份和键盘焦点。
- [x] 7.9 `input-date`（InputDate / InputDateRange）：核对分段、上下界、日期弹层和地区格式并完成共同完成条件；验证空值/非法草稿、范围、只读、清空、语言切换和分段回调。
- [x] 7.10 `input-time`（InputTime）：核对小时制、秒、步长/范围及共享字段并完成共同完成条件；验证未设置与显式 false、12/24 小时切换、隐藏秒和草稿/焦点保留。
- [x] 7.11 `color-picker`（ColorPicker）：核对颜色模型、格式、尺寸、节流和部件边界并完成共同完成条件；验证 RGBA/HEX 与受控值同步、禁用、回调次数及实际尺寸。
- [x] 7.12 `table`（Table）：核对列/状态/事件及 TanStack 能力映射并完成共同完成条件；验证排序、选择、行插入/重排、列宽、虚拟化与空状态，逐条说明保留限制。
- [x] 7.13 `tree`（Tree）：核对选择联动、展开/取消、图标、嵌套、循环和懒加载并完成共同完成条件；验证禁用节点、重排、加载后折叠、过期票据、RTL 与现有辅助技术边界。

## 8. 高级交互与布局组件逐项复查

- [x] 8.1 `command-palette`（CommandPalette）：核对分组、子级、搜索/过滤、延时、快捷键与选择模型并完成共同完成条件；验证返回、键盘选择、取消旧搜索、卸载后结果及焦点恢复。
- [x] 8.2 `navigation-menu`（NavigationMenu）：核对方向、折叠、Tooltip/Popover、颜色/样式和路由职责并完成共同完成条件；验证子级导航、禁用、键盘和紧凑模式重建。
- [x] 8.3 `drawer`（Drawer）：核对吸附点、关闭阈值、方向和手柄/正文职责并完成共同完成条件；验证拖拽/键盘、关闭取消、焦点恢复，保留四边和滚动联动限制的准确说明。
- [x] 8.4 `file-upload`（FileUpload）：核对文件规则、多选、交互/删除/预览和事件并完成共同完成条件；验证取消、过滤、重复/超限、异步返回、禁用后迟到结果，记录原生对话框结果与网站示例的自动化检查范围。
- [x] 8.5 `chart`（Chart）：完成 F07，逐项比较图形、图例默认值、坐标、堆叠、提示与事件并完成共同完成条件；验证系列显隐/重排、空数据、键盘选择和各图形布局，纠正所有相关上游参考说明。
- [x] 8.6 `carousel`（Carousel）：核对 Active/Autoplay/Wrap、方向、按钮/圆点和插件边界并完成共同完成条件；验证暂停、拖拽、删除当前项、首末项和减少动态效果。
- [x] 8.7 `marquee`（Marquee）：核对 repeat、反转、方向、暂停、覆盖层及 ContentKey 并完成共同完成条件；验证悬停/隐藏/卸载停止、内容更新和重复内容的可访问性说明。
- [x] 8.8 `splitter`（Splitter）：核对比例/像素、范围、方向、键盘步进及多面板能力并完成共同完成条件；验证显式 0、上下界、禁用、RTL 和两个面板尺寸约定。
- [x] 8.9 `sidebar`（Sidebar）：核对宽度/折叠/open/断点、mode/side/rail 及内容插槽并完成共同完成条件；验证跨断点重建、受控状态、拖拽尺寸、导航自动关闭和返回焦点。
- [x] 8.10 `header`（HeaderLayout）：核对 Title/Leading/Actions 与移动菜单、切换器、自动关闭职责并完成共同完成条件；验证窄窗口、键盘动作和与 Sidebar 组合的实际行为。
- [x] 8.11 `footer`（FooterLayout）：核对文字、动作和内容部件并完成共同完成条件；验证长中文换行、窄窗口排列、主题覆盖及可操作动作。
- [x] 8.12 `footer-columns`（FooterColumns）：核对列数据、图标、禁用、最小列宽和导航并完成共同完成条件；验证列数变化、RTL、稳定项目身份和点击结果。

## 9. 跨组件集成与完整性验收

- [x] 9.1 检查正式记录与实际 catalog 的 73 项集合、相关函数、F01–F07 和新增问题处置；验证没有缺失记录、错误来源、未说明的不适用项或以抽查替代完成的项目。
- [x] 9.2 审核所有受影响组件的 Gallery 场景、网站参数/预览、API 表、中英文说明及复制程序是否一致；验证生成 Go 文件与源模板一致、独立示例可以编译，生成页面和 WASM 未被手工修改或加入版本控制。
- [x] 9.3 对最终未验证的变更批次执行 `task lint:go`、`task verify`、`task website:check`、`task website:build` 和 `task test:native`；检查通过记录对应当前代码；仅在共享并发状态变化时增加可运行的 race 检查。

2026-11-07 集成复核事项：InputRating 批次的 Go、网站和宽窄单项原生交互已通过。完整原生流程首次停在 CheckboxGroup 的默认换行断言，重跑宽窗口通过、窄窗口停在 Tooltip 计时断言；根因尚未确认。保留 .work/component-audit/rating-final-checks.log 与 rating-native-final.log，在最终集成中复核完整流程稳定性。 同日 Listbox / SelectMenu 批次的最终正式宽窄全流程已通过（38.55s / 23.12s，selection-native-full.log）；保留早期失败记录，最终验收仍需对应全部后续变更。

2026-11-07 ColorPicker 补充：RTL 修正前完整宽窄流程通过（49.31s / 27.04s）。修正后的完整流程在 Input 的 `Toggle input avatar discarded input focus` 断言失败，尚未运行到 ColorPicker；日志为 .work/component-audit/color-picker-rtl-native-full.log。本组件最终临时覆盖专项宽窄通过（1.10s / 1.02s，color-picker-native-focused-final.log），Go 和网站最终检查通过。任务 9.3 需同时复核这一焦点失败，不能用专项代替最终完整流程。

2026-11-07 Table 批次补充：完整宽窄流程通过（47.96s / 29.29s，table-native-full.log），此前 Input 焦点断言本轮通过。最后调整 Gallery 列样式后，最终 lint / verify 与本组件专项宽窄通过（1.06s / 0.92s）；网站全字段检查和构建也通过。未将一次通过视为既有间歇性失败根因已排除，任务 9.3 仍对应后续所有变更验收。

2026-11-07 Tree 批次补充：最终 Go / lint / verify 和网站全字段检查、302 条路由构建通过。本组件原生专项宽窄通过（0.99s / 0.84s，tree-native-focused-2.log），渲染已查看。完整流程在进入 Tree 前停在 FormField 的 `Toggle field label discarded field editor focus`（tree-native-full.log），仍需任务 9.3 核查；没有用专项结果声明完整流程通过。

2026-11-07 CommandPalette 批次补充：最终 Go / lint / verify、网站全字段配置和 302 条路由构建、相关 race 检查通过。完整原生宽窄流程通过（50.37s / 27.04s，command-native-full.log）；最后移除结果外框后，Go 检查及原生专项宽窄再次通过（1.31s / 1.24s，command-native-final.log），渲染已查看。既有间歇性失败本轮没有重现，历史记录保留，任务 9.3 仍需覆盖后续变更。

2026-11-07 NavigationMenu 批次补充：最终 Go / lint / verify、网站全字段配置和 302 条路由构建通过。首次复制程序因常量布尔表达式被 vet 拒绝，已修正；完整原生宽窄通过（44.39s / 27.49s），最终名称验证后组件专项再次通过（0.97s / 0.86s），实际渲染已查看。日志为 navigation-final-go.log、navigation-website-final.log、navigation-native-full.log、navigation-native-final.log；本项没有新增并发状态。

2026-11-07 Drawer 批次补充：最终 lint / verify、网站全字段检查及 302 条路由构建通过（drawer-final-checks-2.log）。首次 Sidebar 固定页脚与关闭入口回归已修正，相关三种模式测试通过。完整原生首次停在 Modal 编辑器焦点断言，未归因；后续宽窄全流程通过（54.03s / 33.32s，drawer-native-full-2.log），最终 Drawer 专项通过（0.88s / 0.79s，drawer-native-final.log），渲染已查看。保留历史失败，最终集成仍需对应后续变更。

2026-11-07 FileUpload 批次补充：最终 lint / verify、网站全字段与 73 个独立示例、302 条路由构建、相关 race 通过；日志为 upload-final-checks-2.log、upload-final-go.log、upload-avatar-final.log 和 upload-race.log。首次完整原生在本组件前停在 Settings 的 Quiet mode 断言，未归因；后续宽窄全流程通过（68.94s / 33.68s，upload-native-full-final.log），最终专项通过（0.86s / 0.82s，upload-native-final.log），实际渲染已查看。内置列表的原生辅助技术子动作与头像回退问题已修正；原生文件选择框本轮未操作，自动化范围在组件记录中明确。

2026-11-07 Chart / Carousel 批次：集中格式化后 lint / verify、网站全字段与 73 个示例、302 条路由构建通过（motion-batch-final-checks.log）。最终原生专项分别宽窄 1.33s / 1.12s、0.72s / 0.68s 通过，渲染已查看。完整首次 Select 焦点后立即输入、第二次 CommandPalette 等待未滚动到的虚拟行，两处测试顺序已修正；第三次完整宽窗口通过 49.38s，窄窗口在 ProgressGroup 的 Reverse progress segments discarded custom legend focus 失败，未归因（motion-batch-native-full-3.log）。保留历史，最终整合需重新验证完整宽窄流程；没有用专项声明完整流程通过。

2026-11-07 Marquee / Splitter 批次的 lint、verify、网站全部字段/独立示例和构建通过；当前完整原生宽窄流程通过（49.50s / 29.63s，marquee-splitter-native-full-2.log）。脚本临时移出系统光标以避免实际位置干扰注入拖动，结束时恢复；目录筛选使用定向 setValue。此前一次导航出现额外字符、历史焦点失败仍保留记录，未宣称统一根因。最后四项组件尚待完成，9.3 继续保持未勾选。

2026-11-07 最终整合：73 个组件均完成，最后四个布局组件的 lint、verify、网站全字段/独立程序和构建通过（final-layout-checks-2.log）；完整 Windows 宽窄原生流程通过 53.35s / 28.77s（final-layout-native-full.log），当前渲染已查看。F282 清理未被读取的四处网站 step 元数据；重新生成的 222 份输出与 3,014 份字段配置程序内容摘要不变，相关回归、生成器及网站构建再次通过（final-metadata-cleanup.log）。73 份记录、全部顶层公开函数归属、F01–F282 正文、官网资料摘要和固定源码路径已核对。历史失败保留，平台与未验证范围见 docs/parity/README.md 的最终验收，不宣称全部历史根因已解决。

- [x] 9.4 汇总逐项固定源码、官网参数资料、Go 渲染/预览回归及原生交互证据，按调整后的范围检查所有必要步骤已执行；验证问题统计、保留差异和平台范围与最终实现一致。无法执行的必要步骤保持待验证并明确原因，不宣称全量验收通过；不再要求浏览器验证。

2026-11-07 用户反馈补充：F283 修正嵌套 Splitter 交点的 3.5 DIP 空隙，保留 1 DIP 布局线和 8 DIP 拖拽区域。Gallery、网站嵌套示例、双语说明及复制程序同步；复用现有测试文件并集中格式化。最终 lint / verify / 网站检查与构建、Windows 宽窄原生完整流程通过（48.12s / 30.31s）；首次 Form 场景等待超时记录保留，详见 docs/parity/splitter.md。原 73 项范围及已完成任务不变。
