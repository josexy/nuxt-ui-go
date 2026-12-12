# MyGo 迁移分支审计记录

本次以 `migrate/mygo-1.0` 的 `66dfae9` 为基线，使用 `git diff main...HEAD` 确定迁移范围。与 `main` 的共同祖先为 `6d4e5ef`，分支差异涉及 531 个文件，其中 `ui/` 下 164 个。以下记录包含本次工作区的修复。运行时和工具链以 [go.mod](../go.mod) 为准，原生行为按 `go mod download -json github.com/egoist/mygo` 返回的源码核对。

## 交互与生命周期

下表沿用原清单编号。单独的数字对应原第 1.1 节，带 `1.2.` 前缀的编号对应原第 1.2 节。

| 原项 | 复现条件和处理 | 回归依据 |
| --- | --- | --- |
| 1、1.2.1–2 | 菜单搜索框聚焦时，空格曾触发选项，字符还可能进入原生菜单的前缀匹配。筛选框现在保留文本和组合输入。根菜单按返回方向键时不关闭，子菜单返回上一级。ContextMenuBase 接收右键、Shift+F10 和定位请求，零尺寸锚点上的 PopoverBase 承载可编辑内容。应用直接打开仍锚定目标。 | `TestMenuFilterLeavesCharacterKeysToEditor`、`TestRootMenuBackArrowKeepsMenuOpen`、`TestMenuSubmenuFilterIMEAndFocusReturn`、原生 `menu-editing-navigation` |
| 1.2.2 | 同一 ID 下更新文字、勾选、回调和子项时，保留打开的子菜单、编辑焦点和自定义内容。行类型或分支身份改变时移除旧处理器及展开元数据。鼠标悬停展开不抢焦点，键盘激活则进入子菜单。搜索框不随列表压缩。 | `TestMenuPublicationKeepsOpenSubmenuAndItsContent`、`TestMenuHoverSubmenuDoesNotStealFilterFocus`、菜单虚拟化与小窗口测试 |
| 2 | Timeline 行交给原生键盘激活。嵌套输入框、复选框和按钮不再触发行选择。Space 松开时激活一次，Enter 在按下时激活。 | `TestTimelineNestedControlsKeepTheirActivation` |
| 3、1.2.15 | 导航模式反复切换曾留下旧按键处理器。稳定触发器只安装一次分发逻辑。增删图标角标保留焦点，横向菜单保留 LabelOnly 标题，展开集合按内容比较。紧凑模式的非空 PopoverOptions 整体替换默认值，保留零延迟和点击模式。 | `TestShellModeChangesKeepTriggerKeyboardOwnership`、`TestShellVerticalExpansionCancellationAndFocus`、`TestShellNavigationScopedDirectionAndLiveMode` |
| 4 | Tooltip 卸载时清除存活锚点上的帮助及当前提示。在同一锚点替换实例时，等待旧实例清理后再注册原生样式。导航提示保持挂载，通过 Disabled 控制。 | `TestTooltipUnmountLeavesSurvivingAnchorWithoutHelp`、`TestTooltipReplacementOnSurvivingAnchor` |
| 5–6 | Popover 展开状态跟随实际浮层。外部关闭、禁用和卸载撤销旧悬停任务，计时结束时重新检查当前意图。定位参数仍在下次打开时生效。重复写入相同值不会产生信号通知。 | `TestPopoverExpandedTracksActualOpenState`、`TestPopoverExternalCloseCancelsPendingHoverOpen`、`TestPopoverHoverDelaysEscapeAndUnmount` |
| 7、1.2.3–4 | Listbox 首次 Tab 及筛选框替换后保留焦点环，清空高亮时清除活动后代。Select 收起时从当前值循环查找同前缀项。CommandPalette 等待搜索时隐藏旧空态，同一 ID 下更新快捷键、加载状态和行内容。 | `TestListboxFocusRingFollowsFirstFocusAndReplacement`、`TestSelectClosedTypeaheadCyclesFromCurrentValue`、`TestCommandUpdatesShortcutsAndPendingEmptyState` |
| 8–9 | InputMenu 清空后保持关闭，仍可原生撤销、重做和继续键入。从首个标签 Shift+Tab 可以离开。 | `TestInputMenuSearchSelectionAndSilentUpdates`、`TestInputMenuTagsTabExitsInBothDirections`、原生 `range-tag-focus` |
| 11、16–17 | ColorPicker 作为一个字段提交和播报，保留 RGBA 草稿、dirty、重置和错误焦点。选择组只播报一次，子项仍暴露具体错误。表单在替换稳定后检查同名字段，覆盖初次重复、后来新增、改名和合法替换。 | `TestColorPickerRegistersOneFormControl`、`TestColorPickerFormDraftAndThemeIsolation`、`TestChoiceGroupErrorAnnouncesOnceAndDescribesItems`、`TestFormRejectsDuplicateFields` |
| 12 | RangeSlider 端点重合时等到首次有效移动再选滑块。点击重合值右侧的轨道可移动上限。覆盖最小、中间、最大值，横向、局部 RTL、纵向和反向。 | `TestRangeSliderOverlappingThumbsSeparateInEitherDirection`、原生拖动及提交计数 |
| 13–15、18 | 主题包装层默认透明。RangeCalendar 通过 Watch 设置月份，静态配置也不在构造时写信号。过渡属性由缓存键统一决定。固定主题的 WithComponent 保留固定标记，Derive 仍可响应外部信号。ChartState.Prepare 的预热读取不参与依赖跟踪。 | `TestNativeThemeWrappersKeepParentBackground`、`TestColorTransitionHelper`、`TestFixedComponentThemeAndReactiveDerive`、Chart 大数据测试 |

## 控件和布局

- **鼠标和键盘焦点**。Tree、评分、滑块、数字步进按钮、导航、选择控件及其他可操作组件保留点击后的焦点，切换到键盘时显示外框。文本编辑保留原有反馈。日历翻月按钮和取色器内部控件由 MyGo 管理，点击后改用键盘时提示所在面板，Tab 仍提示具体控件。
- **焦点归还**。菜单和子菜单、对话框、日期选择、文件移除及面板卸载按输入方式恢复提示。回归覆盖键鼠交替、筛选草稿、选项关闭策略变更、回调次数和再次 Tab 聚焦。
- **Tree、Stepper**。叶子尾部图标交给行处理点击，分页和返回祖先跳过禁用节点。Stepper 已同步恢复焦点后不再延迟抢回新面板的 AutoFocus。
- **PIN、日期与输入**。使用原生 OnComplete。填满或完整替换验证码会通知，覆盖已满的一格不会。静态数字配置保留数字键盘请求，分组宽度计入原生间隔。日期触发器使用单层焦点反馈，空区间以占位色提示且可访问值为空。文本控件按 FocusWithin 着色，隐藏下拉按钮后释放相应间距。
- **InputTags、InputRating**。保留顶层 MaxLength 对编辑草稿的 UTF-16 限制，批量粘贴规则独立。具体错误优先于通用错误，清除按钮遵循 ClearLabel 和图标尺寸。评分 PageUp 到最高分，PageDown 到 1，清零仍由 Clearable 控制。
- **布局和样式**。仅在 Accordion 横排触发器使用 Grow。ChoiceTable 选中后相邻行原先会移动 1 DIP，改用绘制层级保留共用边框。Pagination、Modal、Toast、菜单编辑器和面包屑把原始槽位覆盖交给同一个状态样式绑定。
- **方向和可访问性**。Tabs、菜单、分页、面包屑、选择组和滑块读取挂载位置的书写方向。Breadcrumb 使用导航地标。Icon 可以在装饰图标和带名称图像之间切换。Splitter 在尚未布局时以一个百分点作为默认步长。Table 可以在空提示与 BuildEmpty 间切换。
- **FileUpload**。删除和新增都对回调快照中的内置错误做本地化。网格按挂载行重新测量，移除高行或缩小文字后可收回高度。应用错误保留原文。

### 保留的行为与原生实现选择

| 范围 | 核对结果 |
| --- | --- |
| AvatarGroup、Kbd、User | MyGo For 的同键条目值改变会重建该行，未复现旧值残留。User.Size 覆盖头像和角标尺寸符合既有契约，保留 `TestUserChipFollowsAvatarAndSize`。 |
| SelectMenu、示例清理 | Open 和 SearchTerm 挂载时借用指针，值持续响应。常量 Show、DynamicOn 和动态样式包装本身没有触发静态副作用诊断，保留示例构建器的作用域和清理时机。 |
| Select、InputMenu | 原生 SelectBaseOpen 支持受控开关，SelectBaseMultiple 支持多选，ComboboxBase 支持编辑和选项导航。其导航以挂载选项为基础。本库需要在虚拟列表的未挂载项间导航、按业务 ID 保留高亮、拒绝旧搜索结果并支持多选标签，继续用原生编辑器、List 和浮层组合。 |
| Slider、RangeSlider | SliderBase 无默认外观且上下限可响应，方向和步长在构造时读取。需要动态方向和步长、反向操作、独立滑块样式以及拖动结束提交。原生 RangeSlider 构造时确定范围和步长，保留受控端点、最小间距和独立焦点。 |
| Tabs、Splitter | TabsBase 按索引管理选项并自动激活，当前按业务 ID 支持手动激活。原生 Split 按不同构造函数选择方向和单位，当前切换时需保留面板内编辑状态。 |
| InputNumber、InputTags、InputRating | NumberInput 接受必填数字，TokenField 自带标签接纳策略，Rating 挂载时确定上限。继续复用 TextInputBase、ButtonBase 和原生焦点机制，保留可空值、批量转换与拒绝、动态评分和只读行为。 |
| 其他 | 基础按钮、开关、复选、单选、日历、时间、验证码、颜色面板、表格、树和弹层继续复用原生控件或 Base。Form 保留校验票据，导航和步骤组件保留业务 ID、路由回调与自定义内容契约。 |

MyGo 的 OnKey 追加处理器。应用应将 DropdownMenu 与触发器一起挂载并通过开关信号控制。导航内部已使用稳定分发。对独立存活的任意锚点反复挂卸 DropdownMenu，旧分发虽已停用，原生处理器链仍可能保留空入口。

## 示例与网站

| 范围 | 处理结果 |
| --- | --- |
| Gallery | 只有整数参数吸附步长，小数可输入 0.5 等值。参数随原生撤销和重做同步。桌面展开目录不再改变窄窗口抽屉的状态。 |
| Settings、Data Browser、Command Search | 日期范围初始值为本地当天零点，保留空值和倒序校验。通知使用保存时去除首尾空格的名称。命令搜索示例补充语言配置与容器间距。 |
| 配置与示例 | 按公开类型区分复选框、开关及两种选择组的字段说明。恢复方法值和函数名的默认值提示。补齐 8 项双语 API 说明，移除 6 个废弃样式键及失效的字段判断。 |
| 选项编辑器 | 条件比较区分布尔值、字符串、空值和缺省。导航 4 项、轮播 4 项及两种弹层各 1 项可按条件启用。快捷参数与全部字段共用选项值转换，覆盖字符串、时长和空串复位。 |
| 站点构建 | 将导航使用的 `lucide:layout-grid` 纳入客户端图标包，复建时未再出现图标请求超时。 |

## 文档与生成器

- [使用指南](README.md) 集中说明挂载、借用信号和回调。组件页补齐日期、输入、选择器、菜单、滑块和抽屉的实际接口与槽位。旧 API 的替换方式集中在[迁移指南](migration.md)，平台限制见[兼容性说明](compatibility.md)。
- 更新[项目首页](../README.md)、[变更说明](../CHANGELOG.md)、示例索引、[网站说明](../website/README.md)和[组件 Skill](../skills/nuxt-ui-go/SKILL.md)。修正过期的状态类型、翻译键、交互描述和标题层级。
- `genskill -check` 最初因生成器将中文审计材料当作英文使用文档而失败。生成器只读取 8 篇当前使用指南，并保留含有 “toggle” 的正常用法。回归测试覆盖维护文档隔离与预览指令过滤，75 篇组件参考已重新生成。

## 测试精简与覆盖核对

统计包含生成文件、平台标签和环境变量控制的用例。以下为源码声明数，子测试不单独计数。

| 范围 | 测试文件 | 行数 | 顶层测试 | 基准测试 |
| --- | ---: | ---: | ---: | ---: |
| 全仓 | 110 → 106 | 30,481 → 32,035 | 689 → 722 | 10 → 10 |
| `ui/` | 59 → 57 | 21,302 → 22,491 | 523 → 552 | 8 → 8 |
| `internal/showcase/preview/` | 32 → 32 | 3,939 → 4,115 | 97 → 100 | 0 → 0 |

合并或更名 13 个顶层测试，新增 46 个名称，包含接替用例和新缺陷回归。新增覆盖使总行数和测试数上升。原 689 个测试和 10 个基准均已核对去向。

| 原测试 | 接替测试与保留的断言 |
| --- | --- |
| `TestInputLoadingUsesPartForeground`、`TestInputTrailingLoaderColorAndRTL` | `TestInputLoaderColorAndDirection` 按前后位置与书写方向检查颜色和布局。 |
| `TestBadgeIconOnlyUsesAutomaticSquarePadding`、`TestBadgeIconOnlyWidth`、`TestBadgeSquareKeepsInstancePadding` | `TestBadgeIconPadding` 同时检查自动方形、实际宽度与实例间距优先级。 |
| `TestFadeColorsCached` | `TestColorTransitionHelper` 验证缓存复用、时长隔离和两种属性组合的创建顺序。 |
| `TestButtonInGroup` | `TestFieldGroupCornersFollowDirection` 在真实组内检查尺寸继承、显式尺寸优先级及明暗主题下的双向圆角。 |
| `TestPalettesMatchPilot` | 更名为 `TestPalettesMatchPinnedShades`，保留生成色阶契约。 |
| `TestMotionRemovedFieldsRejected`、`TestNativePinRemovedAppearanceFieldsAreRejected`、`TestNativeDateTimeRemovedFieldsAndSlotsRejected`、`TestTreeRemovedFieldsRejected` | `TestRemovedFieldsAndSlotsRejected` 按组件逐个拒绝已移除字段或槽位。 |
| `TestAdvancedBuildersRequireGoAndRemovedCommandFieldsRejectOverrides` | `TestAdvancedBuildersRequireGo` 保留只能由 Go 配置的构建器检查。命令面板旧字段并入上行，共覆盖 8 个组件。 |
| `TestUploadNativeZoneColorMotion/disabled` | 与 `off` 的配置和断言相同，删除重复子例。它只关闭动画，未覆盖控件禁用。 |

6 个文件的内容按职责归并，另增格式化与 Skill 生成器两个测试文件。

- `ui/migration_audit_external_test.go` 的焦点滚动、表单票据、只读元数据和通知过期分别归入对应功能测试。
- `ui/migration_audit_test.go` 的主题、单位和快捷键检查归入 `theme_internal_test.go` 与 `format_test.go`。`ui/scope_test.go` 的场景由真实 FieldGroup 承接，颜色辅助函数移至 `helpers_internal_test.go`。
- `internal/showcase/` 的 `catalog_integrity_test.go` 和 `validation_migration_test.go` 分别并入 `showcase_test.go`、`reference_fields_test.go`。`internal/cmd/genwebsite/configuration_test.go` 并入同目录 `main_test.go`。

保留原清单 18 组原生行为与文档守卫、按钮槽位与可访问名称、无限行 Textarea、加载期间编辑、动画像素及生命周期断言。子进程入口 `TestLegacyOverridesStillApply` 和 `TestLabelsTranslateInPlace`、原生入口 `TestNativeGallery`、独立 JS/WASM 测试、截图工具和生成的图标测试均保留。

## 验收结果

Go 命令均使用 `CGO_ENABLED=0`。以下结果对应本次工作区，平台范围见表后说明。

| 检查 | 结果 |
| --- | --- |
| Go | `task fmt`、`task lint:go`、`task modernize`、`task verify` 通过。Lint 为 0 项。完整测试、Go vet、MyGo vet、生成一致性及 Windows amd64、Linux amd64、macOS arm64 构建通过。 |
| 文档与规范 | `go run ./internal/cmd/genskill -check`、本地文档链接与锚点检查、`openspec validate migrate-to-mygo-1-0 --strict` 通过。 |
| 网站 | `task fmt:website`、`task website:check`、`task website:build` 通过。75 个独立示例均可编译，150 个双语页面、1,316 个字段与数据用例、3,416 个嵌套用例通过相关检查，预渲染 310 条路由。 |
| 键鼠切换 | 在浏览器抽查 Slider、NavigationMenu、InputDate、ColorPicker、Select、Listbox、Modal、FileUpload 和 DropdownMenu。水平导航菜单的焦点归还用例连续通过 60 次。 |
| 浏览器与 WASM | 复测 10 个条件字段、Kbd.Platform、ColorPicker.Throttle 和 CommandPalette.SearchDelay 的双向同步，确认语言切换保留配置、复制代码保留显式 false。菜单输入 `Change project` 后按 Enter 只执行一次，焦点回到触发器。使用 Go 的 Node 启动器单独运行 `TestChoiceSearchWorkerYieldsToJavaScript` 通过。 |
| Windows 原生 | `task test:native` 在宽窄两个窗口各通过 11 组交互测试，遍历 75 个 Gallery 条目，覆盖菜单输入、按钮点击后用空格激活、滑块点击后用方向键调整、标签焦点退出和重合滑块拖动。`task test:native:smoke` 通过。 |
| 视觉 | 导出 75 个示例的明暗主题共 150 张图，与旧基线比较。136 张尺寸一致，Slider、InputNumber、Calendar、InputDate、InputTime、ColorPicker 和 Chart 的 14 张尺寸变化。抽查上述示例、菜单、分组验证码、标签和浮层，未见意外裁切。像素差异仅作诊断。 |

### 验证边界

- Go 的竞态检测器要求启用 cgo，本仓库配置下 `go test -race` 无法启动。普通测试和跨平台构建均未启用竞态检测。
- 网站构建仍报告大分块、插件耗时、Vue 注解位置和 Nitro 将 `cache-driver.mjs` 作为外部依赖处理的提示。复建未发现新增告警类型。
- 原生交互仅在 Windows 桌面运行。组合输入、局部 RTL、文字缩放、减少动画与访问树通过 Tester 检查。未实测系统输入法、读屏器、真实文件选择器、跨屏 DPI 切换、触摸、移动端软键盘和自动填充，也未在 Linux 或 macOS 桌面执行交互测试。
