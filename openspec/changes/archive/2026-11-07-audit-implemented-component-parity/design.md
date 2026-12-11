# Design

## Context

动机和范围见 [proposal.md](proposal.md)。以下保留提案阶段的预查依据，实施结果以 tasks.md 和逐组件记录为准，不作为 73 个组件的完整验收报告。

### 参考基线与已完成的调查

| 项目 | 已核实的依据 |
| --- | --- |
| Go 仓库 | `caebfdd607e1bafc6038f20ddea3d5089440fb79`；工作区原有未跟踪 OpenSpec 和技能文件，未删除或覆盖 |
| Go / MyGo | `go.mod`：Go `1.27.3`、MyGo `v0.7.4`；已定位模块并读取 `ui/doc.go` |
| 组件范围 | `internal/showcase/catalog.json` 的 73 项，与根包公开 UI 函数、`docs/README.md`、Gallery 注册表相互核对 |
| 发布基线 | `website/package.json` 锁定 `@nuxt/ui 4.12.0`；上游 `v4.12.0` 对应提交 `b1053b8508078274326aa44bb322076ca135aedf` |
| 本地 Vue 源码 | `E:/Codes/Github/ui`，工作区干净，HEAD 为 `200b0bfb7a5666c870742f3f43c83cf09234aed9`，晚于发布标签；只能作为补充快照 |
| 官网 | 2026-11-05 成功读取 73 个对应页面，均返回 200，含 API 内容；已提取字段清单并对照 Go Options 与嵌入字段 |
| 临时资料 | `.work/component-audit/` 保存官网 Markdown、抓取时间、SHA-256 和 API 初始清单；该目录忽略提交，后续正式结论必须进入文档 |
| 提案阶段动态证据 | 当时浏览器读取连续超时，尚未完成交互验收；后续已执行的检查见逐组件记录。用户于 2026-11-05 取消后续浏览器验证要求 |
| 提案阶段测试 | 6 项既有选择控件测试通过，命令和覆盖范围见下文；后续完整检查按实施批次记录 |

上游源码入口为 [固定发布提交](https://github.com/nuxt/ui/tree/b1053b8508078274326aa44bb322076ca135aedf/src/runtime/components)，主题在同一提交的 `src/theme/`，文档在 `docs/content/docs/2.components/`。读取依赖透传行为时，继续追溯该版本的 Reka 类型、实现和 Nuxt composable，不能只看组件接口的显式字段。

发布标签到本地 HEAD 的差异涉及本次范围内的 Button、Card、Chart、Checkbox、CommandPalette、FileUpload、RadioGroup、ScrollArea、SelectMenu、Sidebar、Switch、Table、Toaster，以及 FieldGroup、Select、SelectMenu 的主题等。每项先核对发布版本，再单列发布后的变化。Checkbox 的自定义部分选中图标、隐藏指示器图标和选项组项目图标在发布版本已经存在。

### 已确认的问题与需要判定的差异

以下问题通过源码和官方文档确认，尚未补充新的复现测试或完成视觉验收。影响优先级以实际用户行为为准，不因字段数量多就自动判定严重。

| 编号 | 观察与证据 | 本次处理 |
| --- | --- | --- |
| F01 | `advanced_inputs.go` 的 `CheckboxTriOptions` 没有独立部分选中图标，`controls.go` 在 mixed 分支固定使用减号；[官网 Checkbox](https://ui.nuxt.com/docs/components/checkbox) 和 `Checkbox.vue` 支持 `indeterminateIcon` | 增加兼容的可选图标入口，默认减号保持不变 |
| F02 | `togglePresentation` 在 `IndicatorHidden` 时跳过整个 indicator，label 分支仅构建文字；上游将显式 icon 放在标签上方，未设置 icon 时不补默认图标 | 修正隐藏指示器布局，覆盖无文字、无图标和三态组合 |
| F03 | 两种选项组没有把 `Option.Icon` 传入展示；现有 `docs/inputs.md` 也说明其不生效；[CheckboxGroup](https://ui.nuxt.com/docs/components/checkbox-group) 和 [RadioGroup](https://ui.nuxt.com/docs/components/radio-group) 已支持项目图标 | 多选支持选中图标和隐藏图标；单选支持隐藏指示器时的项目图标；同步更新旧限制说明 |
| F04 | `CheckboxOptions`、`SwitchOptions` 均为 `ToggleOptions` 别名；`RadioGroupOptions`、`CheckboxGroupOptions` 均为 `ChoiceGroupOptions` 别名。Checkbox 不读取加载和未选中图标字段；RadioGroup 不读取 Max | 保留公共类型兼容，按组件明确字段适用性；不得为了让无效字段生效而给 RadioGroup 强加多选语义 |
| F05 | `ChoiceTable` 对单个 Checkbox 也生效，但其上游 variant 仅 list/card；Switch 的 Variant/Indicator 也属于 Go 扩展 | 归类为有效原生扩展，明确说明；不自动删除或改成 panic。组的 table 则是上游现有能力 |
| F06 | `internal/showcase/fields.go` 主要通过 `reflect.Type.Name()` 描述字段；别名丢失组件身份；`Loading` 等说明来自通用字段名。字段测试只配置、生成、渲染，未逐项断言效果 | 在组件绑定层提供适用性说明与枚举语义；只为已确认问题补充可观察结果断言 |
| F07 | `docs/compatibility.md` 的 Chart 限制仍引用 Unovis；[官网 Chart](https://ui.nuxt.com/docs/components/chart) 和固定发布版本使用 TanStack Charts | 更正文档参考，逐项比较现有 Go 图表能力；不引入前端图表依赖 |

另有一些能力差异已经定位到具体参数，但尚未判定是否需要实现，例如 Calendar 的只读及外观配置、ColorPicker 的尺寸和格式、Tooltip 的延时、选择控件的搜索与图标配置。下表对每项给出具体检查目标；这些目标不是已确认缺陷，也不是直接照搬全部 Vue 参数的承诺。

## Goals / Non-Goals

**Goals:**

- 建立可持续维护的组件对应记录，支持从一条结论找到源码、官网、复现场景、修复和验证结果。
- 保持现有 Go 调用方式、持久状态、组件身份和 MyGo 生命周期，优先修复用户能观察到的问题。
- 每个组件完成字段、行为、布局、展示和说明检查后再标记完成；共享实现可以共用修复，但每个受影响组件分别验收。

**Non-Goals:**

- 不引入 Vue/DOM 兼容层、CSS 运行时、Nuxt 路由或新的 MyGo 版本；不实现目录以外的组件。
- 不将所有 Web 专属参数转换为 Go 字段，也不将有效的原生扩展视为错误。
- 不承诺跨字体逐像素一致，不用截图相似度代替状态、键盘和辅助技术验证。
- 不进行官网或本地网站的浏览器操作验证；通过源码、官方参数资料、Go 渲染测试、原生交互和网站检查/构建完成本次验收。

## Decisions

### 1. 每个组件采用同一份复查记录格式

实施时新增 `docs/parity/README.md` 作为索引，在 `docs/parity/<slug>.md` 保存每个已实现入口的结论。目录来源复用现有 showcase，不建立另一个手工组件目录。记录包含：

1. Go 函数、Options、状态和相关函数；发布基线、补充源码提交、官网地址和查询日期。
2. 双向字段表：上游字段/继承来源、Go 对应入口、类型与有效值、实际默认值、继承优先级、显式零值、适用条件、分类和处置。
3. 事件、插槽与样式部件映射；对于构建回调和数据模型表达的能力，说明实际映射，避免仅按名称判断缺失。
4. 行为表：鼠标、键盘、受控更新、禁用/只读、回调次数、焦点、重建与卸载、动态集合身份。
5. 布局表：默认/非默认外观、深浅主题、文字缩放、长中文、窄宽度、LTR/RTL、减少动态效果；不适用项说明原因。
6. 问题编号、复现输入、期望/实际结果、代码或文档处置、Gallery/website 对应场景、验证证据及尚未验证的环境。

记录状态使用“待复查、已确认问题、待验证、已完成”。另设每个维度的验证结果；发现限制但完成调查，可以记录为有已声明限制的已完成，无法执行的必要交互仍保留待验证。不可通过只修改限制说明掩盖可修复的核心行为错误。

采用独立记录是为了避免一张只有组件名称和勾号的表遗漏字段与交互。完整官网抓取内容、截图和日志仍放 `.work/`；正式文档只保存必要结论、稳定来源和证据摘要。

### 2. 用明确规则处理差异

| 分类 | 判断标准 | 处置 |
| --- | --- | --- |
| 等价映射 | Go 已通过参数、指针、状态或回调实现相同行为 | 记录映射并验证，不重复添加字段 |
| 缺失能力 | 参考版本已有、适合当前原生组件、尚无等价入口 | 记录可观察契约，补齐实现和展示；新增复杂模型时先更新该能力的规划 |
| 错误行为 | 参数已存在或已有承诺，但结果偏离约定 | 补充失败复现，修正并验证 |
| 未生效字段 | 类型暴露字段，当前组件不使用 | 优先修复应生效的字段；兼容遗留字段明确标注不适用 |
| 原生扩展 | 上游没有，但 Go 提供有用且有效的行为 | 保留并说明，不冒称上游能力 |
| 平台限制 | DOM、路由、系统后端等限制使行为无法等价 | 说明具体原因和替代方式，不笼统写不支持 |
| 版本差异 | 固定发布版、本地 HEAD、官网存在差别 | 分别列证据，当前变更不自动追随未发布 API |

单独删除已有公开字段或把类型别名改成不同类型，可能破坏用户复合字面量、赋值和嵌入代码，因此本次不采用。确有必要的破坏性变更必须先独立列出受影响调用和迁移设计，不能夹带进例行复查。

### 3. 选择控件优先修复，公共 API 保持兼容

- `CheckboxTriOptions` 增加可选的部分选中图标；将图标选择作为本次构建的数据传给共享展示，默认行为不变。
- `IndicatorHidden` 使用独立标签图标区域。Checkbox 使用显式 `CheckedIcon`；只有自定义图标时也渲染；普通指示器隐藏后，图标尺寸跟随 XS–XL 的盒尺寸而非勾号尺寸，标签、描述居中，不默认显示勾号。
- 选项组复用已有 `Option.Icon`，保持稳定业务值作为 key。CheckboxGroup 将图标用于选中指示器和隐藏图标；RadioGroup 只在隐藏指示器时用项目图标，普通指示器仍是圆点。组级图标默认值、legend 和 loop 的缺口由对应逐项任务继续按固定版本判定，不混入已确认结论。
- 继续使用 MyGo Base 控件与现有 Handle/字段关联，不存储 Element，不引入生命周期有效性判断或 recover。样式变化不得替换持久状态或产生重复提交。
- 三态自定义图标、隐藏图标、项目图标分别补充具有实际结果断言的回归，再检查选择、focus 和通知次数。现有图片差异测试只能覆盖其原有场景，不自动覆盖新组合。

### 4. 参数适用性放在具体组件的绑定层

`fieldSchemas` 继续负责公共 Go 类型信息；组件特有的说明、提示和有效值在 `Demo.Bindings()` 获得函数/绑定身份后补充。不能只通过反射类型名区分 Checkbox 和 Switch，因为别名在运行时解析为同一类型。

优先复用 `ValueField.Description`、`Hint`、`When`、`Choices` 及 `ConfigurationField.vue` 已有显示能力。必要时只增加最小的字段适用性元数据，不建立第二套类型系统。公共字段参考保留完整性，未使用字段显示明确提示；有效原生扩展继续可以配置。参数解释必须按组件、绑定类型和字段定位，不能修改通用 `Loading` 说明而影响 Switch。

网站 API 表的生成同样应用该解释，以免面板标注不适用而 API 表仍承诺生效。`TestAllFieldEditorsUpdateRealViews` 继续作为配置/渲染覆盖；针对 F01–F06 的行为另加实际图标、状态、计数或有效性断言，不机械地为每个字段添加截图测试。

### 5. 73 项逐组件清单

每行均有对应的独立任务。Go 路径相对仓库根目录，Vue 文件位于固定发布版本的 `src/runtime/components/`，主题文件按官网 slug 位于 `src/theme/`；App、Theme、Icon 等没有独立主题文件时追溯其实际配置来源。表中重点是在已读取的 Go 字段与官网 API 基础上确定的具体检查项，不能代替该组件完整的双向字段表。

#### 主题与基础组件（20 项）

| ID / 官网 | Go 实现与关联入口 | Vue 对应 | 必查重点 |
| --- | --- | --- | --- |
| [app](https://ui.nuxt.com/docs/components/app) | `theme.go`：App、DefaultApp | App.vue | 主题、方向、locale、Tooltip/Toast 配置的原生映射；多窗口隔离；portal/nonce 的 Web 边界 |
| [theme](https://ui.nuxt.com/docs/components/theme) | `theme.go`、`style.go`、`scope.go`：Light、Dark、NewTheme、Set、Window、Themed | Theme.vue | 全局/局部/实例优先级；props 与 ui 映射；Optional 零值、字体缩放与减少动态效果 |
| [container](https://ui.nuxt.com/docs/components/container) | `layout.go`：Container | Container.vue | MaxWidth/Padding 默认值、显式 0、父级宽度和窄屏边距 |
| [main](https://ui.nuxt.com/docs/components/main) | `layout.go`：Main | Main.vue | 页面剩余空间、根主题部件、无 Options 时的样式入口与语义 |
| [icon](https://ui.nuxt.com/docs/components/icon) | `button.go`：Icon | Icon.vue | SVG、尺寸、颜色、可访问名称；name/mode/customize 的原生替代 |
| [button](https://ui.nuxt.com/docs/components/button) | `button.go`：Button | Button.vue | 六种样式、Active、Loading、图标顺序、方形/整行布局；自动加载、avatar 与链接属性的映射 |
| [link](https://ui.nuxt.com/docs/components/link) | `button.go`：Link | Link.vue | URL 打开、激活、禁用、焦点；Nuxt 路由和预取限制 |
| [badge](https://ui.nuxt.com/docs/components/badge) | `display.go`：Badge | Badge.vue | 有效样式、Square、前后图标、组内尺寸；avatar 内容映射 |
| [card](https://ui.nuxt.com/docs/components/card) | `layout.go`：Card | Card.vue | Title/Description、Header/Footer 与默认内容优先级、各样式间距 |
| [alert](https://ui.nuxt.com/docs/components/alert) | `feedback.go`：Alert | Alert.vue | 方向默认值、图标、动作、关闭按钮配置与回调；长描述换行 |
| [avatar](https://ui.nuxt.com/docs/components/avatar) | `display.go`：Avatar | Avatar.vue | 图片/文字/图标回退、Alt、Color、Size；chip 组合与网络图片职责 |
| [avatar-group](https://ui.nuxt.com/docs/components/avatar-group) | `display.go`：AvatarGroup | AvatarGroup.vue | Max 未设置/0、超额人数、重叠顺序、继承色彩/尺寸、稳定 ID |
| [chip](https://ui.nuxt.com/docs/components/chip) | `display.go`：Chip | Chip.vue | show 与 Hidden、standalone 与空内容、四角位置、Inset、RTL |
| [separator](https://ui.nuxt.com/docs/components/separator) | `layout.go`：Separator | Separator.vue | 横纵方向、尺寸、线型、文字/图标/avatar/内容优先级、decorative 语义 |
| [kbd](https://ui.nuxt.com/docs/components/kbd) | `display.go`：Kbd、FormatKey | Kbd.vue | 各平台键名、多个键的组合、样式/颜色/尺寸及非交互语义 |
| [skeleton](https://ui.nuxt.com/docs/components/skeleton) | `feedback.go`：Skeleton | Skeleton.vue | 显式宽高/0、占位布局、动画与减少动态效果、样式覆盖 |
| [progress](https://ui.nuxt.com/docs/components/progress) | `feedback.go`：Progress | Progress.vue | Max、未知进度、方向反转、数值边界；status/animation/值说明的对应能力 |
| [progress-group](https://ui.nuxt.com/docs/components/progress-group) | `feedback.go`：ProgressGroup | ProgressGroup.vue | 分段累计、Max、图例与 status、纵向长度、空数据和原生扩展 |
| [empty](https://ui.nuxt.com/docs/components/empty) | `feedback.go`：Empty | Empty.vue | 加载图标、尺寸/样式、Actions/Footer、avatar 对应方式及空内容 |
| [user](https://ui.nuxt.com/docs/components/user) | `display.go`：User | User.vue | 无 avatar 默认行为、方向、chip、激活/禁用、描述与导航职责 |

#### 输入与选择（13 项）

| ID / 官网 | Go 实现与关联入口 | Vue 对应 | 必查重点 |
| --- | --- | --- | --- |
| [input](https://ui.nuxt.com/docs/components/input) | `input.go`：Input | Input.vue | 有效样式、maxlength、只读/密码/清空、图标加载、受控编辑、IME、提交与 change |
| [textarea](https://ui.nuxt.com/docs/components/textarea) | `input.go`：Textarea | Textarea.vue | Rows/MaxRows/AutoResize、换行/滚动、继承 InputOptions 字段实际用途、读写与回调 |
| [form-field](https://ui.nuxt.com/docs/components/form-field) | `fields.go`：FormField | FormField.vue | 标签关联、Required、Help/Hint/Error 优先级、横向布局、校验触发与字段映射 |
| [field-group](https://ui.nuxt.com/docs/components/field-group) | `fields.go`：FieldGroup | FieldGroup.vue | 尺寸/禁用继承、横纵拼接、RTL 圆角、嵌套字段上下文与焦点 |
| [checkbox](https://ui.nuxt.com/docs/components/checkbox) | `controls.go`、`advanced_inputs.go`：Checkbox、CheckboxTri | Checkbox.vue | F01/F02/F04/F05；三态、必填映射、指示器、标签/描述、图标、Space 与字段激活 |
| [switch](https://ui.nuxt.com/docs/components/switch) | `controls.go`：Switch | Switch.vue | Loading 禁止切换、三种图标、轨道/滑块、Variant/Indicator 扩展、RTL、焦点与通知 |
| [checkbox-group](https://ui.nuxt.com/docs/components/checkbox-group) | `controls.go`：CheckboxGroup | CheckboxGroup.vue | F03；项目/组图标、legend、loop、Max=0 与达限焦点、表格边框、重排身份 |
| [radio-group](https://ui.nuxt.com/docs/components/radio-group) | `controls.go`：RadioGroup | RadioGroup.vue | F03/F04；隐藏项目图标、Max 不适用、legend/loop、方向键、禁用跳过、横纵布局 |
| [slider](https://ui.nuxt.com/docs/components/slider) | `controls.go`、`range_slider.go`：Slider、RangeSlider | Slider.vue | 标量/范围映射、Min/Max/Step 默认值、最小间隔、纵向/RTL/Inverted、change/commit |
| [select](https://ui.nuxt.com/docs/components/select) | `select.go`、`select_multiple.go`：Select、SelectMultiple | Select.vue | 单多选、空值、选项描述、图标/Loading/Highlight、弹出状态、选择回调与稳定值 |
| [input-menu](https://ui.nuxt.com/docs/components/input-menu) | `select.go`：InputMenu、SearchSelect | InputMenu.vue | 编辑/选择模式、多选、创建、搜索清理、外部过滤、键盘高亮、清空和只读 |
| [popover](https://ui.nuxt.com/docs/components/popover) | `popover.go`：Popover | Popover.vue | hover/click、延时、定位/边界、受控打开、dismissible、嵌套关闭、箭头/portal 限制 |
| [scroll-area](https://ui.nuxt.com/docs/components/scroll-area) | `fields.go`：ScrollArea | ScrollArea.vue | 横纵/双向滚动、嵌套事件、滚动条与状态；items/virtualize/shadow 的原生对应 |

#### 弹层与导航（15 项）

| ID / 官网 | Go 实现与关联入口 | Vue 对应 | 必查重点 |
| --- | --- | --- | --- |
| [tooltip](https://ui.nuxt.com/docs/components/tooltip) | `modal.go`：Tooltip | Tooltip.vue | 默认及可配置延时、键盘触发、Open、Disabled、Kbds、文本宽度和可悬停内容 |
| [modal](https://ui.nuxt.com/docs/components/modal) | `modal.go`：Modal、ModalWithOptions | Modal.vue | Overlay/Dismissible/CloseButton 显式 false、全屏、滚动正文、焦点恢复、卸载和关闭次数 |
| [slideover](https://ui.nuxt.com/docs/components/slideover) | `modal.go`：Slideover | Slideover.vue | 四边位置、Extent、共享 ModalOptions 有效性、inset、进入退出、嵌套焦点 |
| [toast](https://ui.nuxt.com/docs/components/toast) | `toast.go`：Toast、ToastViewport、CloseToast | Toast.vue、Toaster.vue | Timeout/队列/暂停、关闭与动作、Progress、方向、viewport 默认值及滑动限制 |
| [dropdown-menu](https://ui.nuxt.com/docs/components/dropdown-menu) | `menu.go`：DropdownMenu | DropdownMenu.vue | Size、禁用、选择项类型、子菜单、快捷键、图标、过滤能力、焦点恢复 |
| [context-menu](https://ui.nuxt.com/docs/components/context-menu) | `menu.go`：ContextMenu | ContextMenu.vue | 右键与键盘菜单、定位、禁用、打开控制、嵌套菜单和触屏延时的适用范围 |
| [tabs](https://ui.nuxt.com/docs/components/tabs) | `navigation.go`：Tabs | Tabs.vue | pill/underline 映射、自动/手动激活、KeepMounted、横纵/RTL、删除与重排 |
| [collapsible](https://ui.nuxt.com/docs/components/collapsible) | `disclosure.go`：Collapsible | Collapsible.vue | 受控打开、Disabled、KeepMounted 与卸载、焦点及通知 |
| [accordion](https://ui.nuxt.com/docs/components/accordion) | `disclosure.go`：Accordion | Accordion.vue | 单多展开、Collapsible 默认值、KeepMounted、键盘导航、图标和稳定项目值 |
| [breadcrumb](https://ui.nuxt.com/docs/components/breadcrumb) | `navigation.go`：Breadcrumb | Breadcrumb.vue | 分隔图标/颜色、MaxItems 扩展、当前项/禁用、图标与 RTL、导航回调 |
| [pagination](https://ui.nuxt.com/docs/components/pagination) | `navigation.go`：Pagination | Pagination.vue | 首末页、SiblingCount 与兼容 Siblings、ShowEdges/Controls、Active 样式、数据缩减 |
| [stepper](https://ui.nuxt.com/docs/components/stepper) | `navigation.go`：Stepper | Stepper.vue | Linear 默认值、CanSelect、受控步骤、完成/禁用、横纵连接线与键盘 |
| [timeline](https://ui.nuxt.com/docs/components/timeline) | `navigation.go`：Timeline | Timeline.vue | Current/CurrentID、Reverse、方向、select、图标及首尾连接线 |
| [banner](https://ui.nuxt.com/docs/components/banner) | `notices.go`：Banner | Banner.vue | 受控显示、close/closeIcon 映射、动作、持久关闭职责、单行与窄屏布局 |
| [error](https://ui.nuxt.com/docs/components/error) | `notices.go`：ErrorView | Error.vue | Status/Title/Description、Retry/Actions、clear/redirect 的原生职责 |

#### 表单与数据（13 项）

| ID / 官网 | Go 实现与关联入口 | Vue 对应 | 必查重点 |
| --- | --- | --- | --- |
| [form](https://ui.nuxt.com/docs/components/form) | `form.go`：Form、FormState | Form.vue | 字段注册、校验/错误聚焦、提交中禁用、嵌套/隐藏字段、异步结果和重复提交 |
| [input-number](https://ui.nuxt.com/docs/components/input-number) | `number.go`：InputNumber | InputNumber.vue | 空值、Min/Max/Step、精度、横纵按钮、滚轮/格式化能力、非法草稿与回调 |
| [input-tags](https://ui.nuxt.com/docs/components/input-tags) | `advanced_inputs.go`：InputTags | InputTags.vue | 分隔符、AddOnPaste/Tab/Blur、重复/数量/长度、删除、只读、失焦与事件顺序 |
| [pin-input](https://ui.nuxt.com/docs/components/pin-input) | `advanced_inputs.go`：PinInput | PinInput.vue | 数字/文本、Mask、分隔、Length、粘贴、完成通知、单编辑器焦点与 OTP 边界 |
| [input-rating](https://ui.nuxt.com/docs/components/input-rating) | `advanced_inputs.go`：InputRating | InputRating.vue | Max/length、step 与整数值模型、Hoverable 默认值、Clearable、只读、方向与焦点角色 |
| [listbox](https://ui.nuxt.com/docs/components/listbox) | `listbox.go`、`listbox_data.go`：Listbox | Listbox.vue | 单多选、SelectionBehavior、Loop、Hover、方向、Size/Color/过滤映射、虚拟列表身份 |
| [select-menu](https://ui.nuxt.com/docs/components/select-menu) | `listbox.go`：SelectMenu | SelectMenu.vue | 搜索/创建/清空/加载、搜索项重置、空/错误态、图标配置、过期搜索结果、弹出焦点 |
| [calendar](https://ui.nuxt.com/docs/components/calendar) | `date_time.go`：Calendar、SelectDate | Calendar.vue | 单日期/范围、上下界、禁用/只读、周起始、受控月份；外观/多月/视图控制的能力差异 |
| [input-date](https://ui.nuxt.com/docs/components/input-date) | `date_input.go`、`date_segments.go`：InputDate、InputDateRange | InputDate.vue | 单值/范围分段、边界、Calendar 打开、只读、地区顺序、草稿和事件；时区/时间粒度限制 |
| [input-time](https://ui.nuxt.com/docs/components/input-time) | `date_input.go`、`date_segments.go`：InputTime | InputTime.vue | TwelveHour 未设置/false、Seconds、分段导航、步长/范围能力、语言切换保留草稿 |
| [color-picker](https://ui.nuxt.com/docs/components/color-picker) | `color_picker.go`：ColorPicker | ColorPicker.vue | ui.Color 与 format、Size/throttle、RGBA/HEX 同步、禁用、内部部件样式边界 |
| [table](https://ui.nuxt.com/docs/components/table) | `data.go`：Table、TableState、TableColumn | Table.vue | 排序、选择、行 ID、列宽、空/加载状态、键盘、虚拟化；TanStack 扩展能力边界 |
| [tree](https://ui.nuxt.com/docs/components/tree) | `tree.go`、`tree_view.go`：Tree、TreeState | Tree.vue | 单多选、父子联动、展开图标、Nested/Loop、取消事件、懒加载票据、RTL 和辅助技术限制 |

#### 高级交互与布局（12 项）

| ID / 官网 | Go 实现与关联入口 | Vue 对应 | 必查重点 |
| --- | --- | --- | --- |
| [command-palette](https://ui.nuxt.com/docs/components/command-palette) | `command_palette.go`：CommandPalette | CommandPalette.vue | 搜索/分组/限制、快捷键、子级返回、过滤、异步取消、选择与模态组合边界 |
| [navigation-menu](https://ui.nuxt.com/docs/components/navigation-menu) | `shell.go`：NavigationMenu | NavigationMenu.vue | 横纵/折叠、tooltip/popover、激活/禁用、颜色/样式、子级导航及 mega menu 限制 |
| [drawer](https://ui.nuxt.com/docs/components/drawer) | `motion.go`：Drawer | Drawer.vue | SnapPoints、拖拽距离/速度、Dismissible、焦点、关闭；方向/滚动联动已声明限制 |
| [file-upload](https://ui.nuxt.com/docs/components/file-upload) | `file_upload.go`：FileUpload、FileUploadState | FileUpload.vue | accept/多选/数量规则、交互/删除/预览、取消、迟到结果、真实对话框与浏览器样例边界 |
| [chart](https://ui.nuxt.com/docs/components/chart) | `chart.go`、`chart_data.go`、`chart_draw.go`：Chart | Chart.vue | F07；六种 Go 图形与上游类型、默认图例/高度、堆叠/坐标/提示、选择事件、稳定系列 ID |
| [carousel](https://ui.nuxt.com/docs/components/carousel) | `motion.go`：Carousel | Carousel.vue | Active/Autoplay/Wrap、arrows/dots、纵向、拖拽边界、删除当前项、暂停和减少动态效果 |
| [marquee](https://ui.nuxt.com/docs/components/marquee) | `motion.go`：Marquee | Marquee.vue | Repeat 对应方式、方向/反转、暂停、Overlay、ContentKey、卸载与重复内容可访问性 |
| [splitter](https://ui.nuxt.com/docs/components/splitter) | `splitter.go`：Splitter | Splitter.vue | 比例/像素、Min/Max 显式 0、方向/禁用、键盘步进、两个面板与多面板限制 |
| [sidebar](https://ui.nuxt.com/docs/components/sidebar) | `sidebar.go`：Sidebar、SidebarState、SidebarScope | Sidebar.vue | 宽度/折叠/断点、受控 open 与 collapsed、mode/side/rail 映射、切换卸载、焦点恢复 |
| [header](https://ui.nuxt.com/docs/components/header) | `shell.go`：HeaderLayout | Header.vue | Title/Leading/Actions、导航与移动菜单职责、mode/toggle/autoClose 的映射、窄屏布局 |
| [footer](https://ui.nuxt.com/docs/components/footer) | `shell.go`：FooterLayout | Footer.vue | Text/Actions 与内容部件映射、默认布局、长文字及换行 |
| [footer-columns](https://ui.nuxt.com/docs/components/footer-columns) | `footer_columns.go`：FooterColumns | FooterColumns.vue | 列数据/图标/禁用、MinColumnWidth、换列、RTL、OnNavigate 和项目身份 |

### 6. 每个组件的验收与同步方式

逐项顺序为：固定源码和官网参数核对 → 记录每条差异及处置 → 复现用户可观察问题 → 最小修正 → 同步展示与说明 → 运行相关测试并验证交互 → 更新该项结论。先处理 Checkbox，再处理共享选择控件，其余按表分组逐一执行。

所有组件都检查有效默认值、公开字段适用性及基本显示；可交互组件检查适用的鼠标/键盘/受控状态；复杂弹层、数据列表、异步组件分别增加关闭焦点、重排、取消和过期结果场景。没有必要对无状态组件运行表单或异步测试，也不以全组合测试堆积代替对具体失败的验证。

Gallery 使用 `internal/gallery/pages_*.go` 中的独立原生场景；website 复用 `internal/showcase/catalog.json`、`api-notes.json`、`fields.go`、`values.go`、`functions.go` 和生成器。需要修改 API 默认值说明时同步 `internal/cmd/genwebsite` 的相关逻辑。执行 `pnpm --dir website prepare:site`，只纳入 README 要求跟踪的生成 Go 文件，不直接编辑生成的页面、JSON 索引或 WASM。

每项完成必须给出 Gallery 场景、网站组件页/控件、双语文案、复制程序的对应关系；没有展示变更则说明原因。截图和日志写入 `.work/`，不能声称 Canvas 已证明原生屏幕阅读器或系统文件对话框行为。

### 7. 验证策略

本轮已运行：

```powershell
$env:CGO_ENABLED='0'
go test . -run 'Test(CheckboxUsesCheckedIcon|CheckboxGroupMaxKeepsItemsFocusable|TriCheckboxFormFieldActivation|ParityChoiceHiddenCardHasSelectedAppearance|ParityChoiceHighlightUnchecked|ChoiceGroupsAndSwitch)$' -count=1
```

结果通过。这些测试检查现有选择行为，不覆盖自定义部分选中图标、隐藏标签图标或组项目图标，不能用于宣告 F01–F03 已验证。

按用户于 2026-11-06 的调整，优先复用现有测试，只为已确认且现有测试无法覆盖的缺陷增加必要回归，不为每个字段重复编写测试。逐个复查组件，相关组件可合并为开发批次；完成该批代码、Gallery、网站和文档后统一运行 goimports，不在每次编辑后格式化。

每批先运行相关 `ui.NewTester` 回归和受影响 Gallery/showcase 测试，共享代码涉及的组件一并检查。随后按仓库要求执行 `task lint:go`、`task verify`、`task website:check`、`task website:build`。同一未变更批次通过后不重复运行全部检查。

布局和交互变更检查 Go 测试渲染结果，并使用 `task test:native` 验证原生 Gallery；首帧 smoke 不能替代相关交互。根据用户于 2026-11-05 的明确调整，停止官网和本地网站的浏览器验证，未执行的浏览器步骤不再作为完成条件。网站仍通过共享预览测试、参数与复制程序一致性检查及静态构建验收。已有浏览器观察可以保留为补充证据，但不得扩大其覆盖范围。只有引入或修改共享并发状态时才增加环境支持的 race 检查。

中文文档按用户要求使用自然表达和完整技术词汇，不使用夸张动词、临时缩略语或引号包装普通概念；保留参数、类型和通行技术术语的准确名称。网站同步英文表述，避免两种语言承诺不同能力。

## Risks / Trade-offs

- [官网与固定版本漂移] → 每条结论保存发布提交、补充提交和查询日期，优先阅读发布版本，同名参数也检查实际语义。
- [共享 Options 修复影响其他控件] → 公共类型保持兼容，组件绑定层补充适用性，针对所有使用同一展示函数的控件验证。
- [把有意限制当作缺陷，或把缺陷写成限制] → 使用差异分类表，给出代码依据、替代方案和处置理由；可修复的核心交互必须修复。
- [73 项范围大，容易以抽查代替完成] → 每项独立任务、独立记录、独立完成条件；未验证项保持未完成，允许分批实施但最终覆盖整个清单。
- [字体、DPI 和后端影响视觉结果] → 比较结构、间距、方向、可用尺寸和焦点，记录字体/缩放/平台，不追求不合理的逐像素等同。
- [既有测试只证明渲染成功] → 仅为确认的问题增加值、几何、图标或回调断言，并进行真实操作；不把所有字段都改成重复截图测试。

## Migration Plan

1. 实施开始时检查两处工作区是否偏离记录的提交，保留用户新修改；固定参考仍使用提交内容，不切换或重置上游仓库。
2. 先建立正式复查记录与参数适用性，再依次完成选择控件和其余组件。已确认的代码问题与对应展示在同一批次更新。
3. 对新增字段保持零值等于原默认行为。有效原生扩展保留；未使用的兼容字段在参考与面板中清楚标注。
4. 每批保存可复现的验证记录；不自动提交或发布。需要回退时只撤回该批组件、展示和生成文件的对应改动，不清理用户文件。
5. 完成全部清单与验收后再汇总结果。完整检查通过不等于所有人工平台验证通过，剩余限制必须明确列出。
