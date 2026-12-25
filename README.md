# 家庭健康档案

本地家庭医疗健康档案管理系统：一个服务下可维护多个家庭成员，每个成员拥有独立的基本健康信息、病历记录与体检记录，支持病历与体检报告附件上传、异常指标筛选、指标历史分析。所有数据保存在本地 SQLite 文件与本地磁盘中，不上传云端。

## 功能特性

- **成员管理**：创建/编辑/删除多个成员档案，记录与本人关系（本人/配偶/父母/子女/其他）、性别、出生日期、手机号、头像地址、备注；自动计算年龄。
- **基本信息**：身高、体重、BMI（自动计算并保留 1 位小数）、血型、过敏史、慢性病史、家族史、当前用药计划、生活习惯。
- **病历记录**：每人独立维护，支持门诊病历、急诊病历、住院病历、体检报告、检查检验报告、处方用药、手术记录、疫苗接种、其他共 9 种类型；区分就诊类型（门诊/急诊/住院/其他）；记录标题、就诊日期、病历号、医院、科室、医生、主诉、现病史、既往史、过敏史、体格检查、辅助检查、诊断、治疗/处置、医嘱、治疗结果、备注，以及医疗总费用、医保统筹支出、个人账户支出、个人现金支出、个人自费、个人自付 6 项费用信息。
- **检索与时间线**：按类型、起止日期、关键词（标题/医院/诊断/主诉）筛选，分页，按就诊日期倒序的时间线。
- **病历附件**：每条病历可上传多个带分类（病历/发票/费用清单/检查检验报告/其他）的 jpg/jpeg/png/webp/pdf 附件（单文件默认最大 20MB，单次最多 10 个），支持页内弹窗预览（图片直接展示、PDF 内嵌阅读器）、下载与删除；校验真实 MIME 防止伪装扩展名；删除病历时同步清理磁盘文件。图片预览支持左右旋转、全屏、缩放，旋转与缩放仅通过前端 CSS 视图变换实现，不修改原文件。
- **体检记录**：每人独立维护多次体检记录（体检日期、标题、机构、报告号、阳性结果/异常情况汇总、医生建议、备注），记录全部指标检测结果（指标名称/编码、分类、结果值、单位、参考区间、异常标记、异常说明、指标说明），支持体检报告 PDF 上传、页内预览与下载；内置约 60 项常用体检指标字典，按数值与参考区间、箭头或文本自动判定异常（偏高/偏低/异常/正常/未判定）。
- **指标分析**：体检详情内支持「仅看异常」、按指标分类、关键词筛选；「指标分析」子页签左侧支持仅看异常指标（筛出有历史异常的指标并展示异常次数）、按指标分类、体检记录、关键词筛选，右侧展示所选指标的历史趋势图、历史对比表（含多年数值/文本变化、参考区间、变化幅度），并支持按体检记录筛选历史记录；体检列表与指标列表均支持收起/展开。
- **交互体验**：体检结果表格支持拖拽表头调整列宽并按表格类型记忆到浏览器本地；所有删除操作统一在弹窗内手动输入指定确认文字后才会执行；发票附件后的金额输入框用于手动补充或修改单张发票金额。
- **登录与账号管理**：Cookie 会话（HttpOnly、SameSite=Lax，7 天有效）；登录失败统一返回「账号或密码错误」，不区分账号不存在/密码错误/账号禁用/触发锁定；支持账号新增、改密、启用/禁用、删除（不能禁用或删除当前登录账号）；密码使用 bcrypt 哈希存储。
- **登录防爆破**：内存按 IP+用户名、IP、用户名三个维度统计失败次数，超过阈值锁定 15 分钟，锁定期间即使密码正确也统一返回 401。
- **档案概览**：成员基本信息 + 年龄 + BMI + 病历数量 + 最近一次就诊。
- **内置前端页面**：Go `embed` 内嵌单文件页面，浏览器打开 `http://localhost:8080` 即可使用，无需 Node 构建；包含登录页、账号管理、附件预览弹窗、删除成员需手动输入姓名二次确认。
- **软删除与级联**：删除成员时级联隐藏其病历、体检记录与附件记录；删除病历时清理附件记录与磁盘文件。
- **本地优先**：零外部依赖，`go run ./cmd/server` 即可启动，数据全部在 `./data/` 下。

## 技术栈

| 层次 | 选型 |
|---|---|
| 语言 | Go 1.22+ |
| Web 框架 | Gin |
| ORM | GORM |
| 数据库 | SQLite 本地单文件（纯 Go 驱动 `github.com/glebarez/sqlite`，免 CGO） |
| 配置 | 环境变量 + 可选 `.env`（`godotenv`） |
| 日志 | 标准库 `log/slog` |
| 文件存储 | 本地磁盘 `./data/uploads/`，UUID 重命名 |
| 测试 | 标准库 `testing` + `net/http/httptest` |
| 前端 | 原生 HTML/CSS/JS，`embed` 内嵌 |

## 目录结构

```
.
├── cmd/server/main.go              # 入口：加载配置、初始化数据库、启动与优雅关闭
├── internal/
│   ├── config/config.go            # 环境变量配置
│   ├── model/model.go              # GORM 模型与枚举中文映射
│   ├── database/database.go        # SQLite 初始化与 AutoMigrate
│   ├── database/seed.go            # 按环境变量幂等创建初始账号
│   ├── database/checkup_seed.go    # 幂等初始化体检指标字典
│   ├── apperr/apperr.go            # 业务错误类型（携带 HTTP 状态码）
│   ├── repository/                 # 数据访问层
│   ├── service/                    # 业务逻辑、校验、DTO、登录防爆破、体检规则
│   ├── handler/                    # Gin 接口处理与统一响应
│   ├── middleware/                 # Recovery / 日志 / CORS / RequireAuth
│   └── router/router.go            # 路由注册与依赖装配
├── web/
│   ├── embed.go                    # 内嵌前端静态资源
│   └── index.html                  # 单文件前端页面
├── scripts/smoke.sh                # 端到端 curl 冒烟脚本
├── .env.example                    # 环境变量示例
├── Makefile                        # run / build / test / vet / tidy / smoke
└── README.md
```

## 快速开始

```bash
# 1. 复制环境变量示例并配置初始账号
cp .env.example .env
# 编辑 .env，填写 INIT_ACCOUNT_USERNAME 与 INIT_ACCOUNT_PASSWORD

# 2. 启动服务（自动创建 ./data/health.db 与 ./data/uploads/）
go run ./cmd/server

# 3. 浏览器打开，使用自行配置的初始账号登录
open http://localhost:8080

# 4. 健康检查（无需登录）
curl http://localhost:8080/healthz
```

说明：首次启动时，仅当同时配置了 `INIT_ACCOUNT_USERNAME` 与 `INIT_ACCOUNT_PASSWORD` 才会自动创建初始账号；账号已存在时不会覆盖密码；两项均留空则不自动创建账号，仅配置其中一项会导致启动报错。

其他常用命令：

```bash
make build   # 构建二进制到 bin/health-server
make test    # 运行全部测试
make vet     # 静态检查
make smoke   # 启动临时服务并跑通端到端冒烟脚本
```

### 环境变量

可复制 `.env.example` 为 `.env`，或直接以环境变量传入：

| 变量 | 默认值 | 说明 |
|---|---|---|
| `PORT` | `8080` | 服务监听端口 |
| `DB_PATH` | `./data/health.db` | SQLite 数据库文件路径 |
| `UPLOAD_DIR` | `./data/uploads` | 附件上传目录 |
| `MAX_UPLOAD_MB` | `20` | 单个附件最大大小（MB） |
| `INIT_ACCOUNT_USERNAME` | 空 | 首次启动自动创建的初始账号用户名 |
| `INIT_ACCOUNT_PASSWORD` | 空 | 首次启动自动创建的初始账号密码 |

## 数据与隐私

- 运行期数据全部落在本地：`data/health.db`（SQLite）、`data/uploads/`（附件）、`data/server.log`（日志）。
- `.gitignore` 已排除 `data/`、`bin/`、`*.db`、`.env`、`.DS_Store`、`.trae/`、`.screenshots/`、`scripts/import_records.py`、`scripts/import_checkups.py`、`__pycache__/`，避免个人健康数据、附件、账号信息与本地资料被提交到版本库。
- 初始账号不硬编码在源码中，由环境变量配置；密码以 bcrypt 哈希存储，接口永不返回密码字段。

## 接口文档

- 所有业务接口前缀：`/api/v1`
- 统一响应结构：`{ "code": 0, "message": "ok", "data": ... }`
- 错误时 `code` 非 0 且与 HTTP 状态码一致：`400` 参数/业务校验错误、`401` 未登录/登录失败、`404` 资源不存在、`409` 账号重名冲突、`500` 内部错误
- 除 `GET /healthz`、`GET /`、`POST /api/v1/auth/login` 外，其余 `/api/v1` 接口均需登录（Cookie `hm_session`），未登录返回 401「未登录或登录已过期」
- 分页 `data` 结构：`{ "list": [], "total": 0, "page": 1, "page_size": 20 }`
- JSON 字段统一 snake_case；日期字段使用 `YYYY-MM-DD`；时间使用东八区（Asia/Shanghai）

### 登录与账号接口

| 方法 | 路径 | 需登录 | 说明 |
|---|---|---|---|
| POST | `/api/v1/auth/login` | 否 | 登录，JSON `{username, password}`；成功后下发 HttpOnly `hm_session` Cookie，返回 `{account}` |
| POST | `/api/v1/auth/logout` | 是 | 退出登录，删除会话并清除 Cookie |
| GET | `/api/v1/auth/me` | 是 | 当前登录账号信息 |
| GET | `/api/v1/accounts` | 是 | 账号列表（不含密码字段） |
| POST | `/api/v1/accounts` | 是 | 创建账号，JSON `{username, password, status?}`；用户名重复返回 409 |
| PUT | `/api/v1/accounts/:id` | 是 | 更新密码/状态，JSON `{password?}` 或 `{status?}` |
| DELETE | `/api/v1/accounts/:id` | 是 | 删除账号并撤销其全部会话（不能删除当前登录账号） |

规则：

- 用户名 trim 后 3-50 位，仅允许 `[A-Za-z0-9_.-]`；密码 6-72 字节；密码以 bcrypt 哈希存储，接口永不返回。
- 登录失败（账号不存在、密码错误、账号禁用、触发防爆破锁定）统一返回 401 `账号或密码错误`。
- 修改密码或禁用账号会撤销该账号已有会话（修改当前账号密码时保留当前会话）。
- 不能禁用或删除当前登录账号（返回 400）。
- 防爆破阈值（进程内存存储，重启清空，锁定 15 分钟）：同一 IP+用户名 15 分钟内失败 5 次；同一 IP 失败 20 次；同一用户名失败 10 次。

### 成员接口

| 方法 | 路径 | 说明 |
|---|---|---|
| POST | `/api/v1/members` | 创建成员 |
| GET | `/api/v1/members` | 成员列表（含年龄、BMI） |
| GET | `/api/v1/members/:id` | 成员详情 |
| PUT | `/api/v1/members/:id` | 更新成员基本信息（仅更新传入字段） |
| DELETE | `/api/v1/members/:id` | 软删除成员（级联其病历/体检/附件记录） |
| GET | `/api/v1/members/:id/summary` | 档案概览（基本信息 + record_count + latest_record） |

枚举说明：

- `relation`：`self` 本人 / `spouse` 配偶 / `parent` 父母 / `child` 子女 / `other` 其他
- `gender`：`male` / `female` / `unknown`（默认 `unknown`）
- `blood_type`：`A` / `B` / `AB` / `O` / `other` / `unknown`（默认 `unknown`）

### 病历接口

| 方法 | 路径 | 说明 |
|---|---|---|
| POST | `/api/v1/members/:id/records` | 新增病历 |
| GET | `/api/v1/members/:id/records` | 病历列表（支持类型/日期/关键词筛选与分页） |
| GET | `/api/v1/records/:id` | 病历详情（含附件） |
| PUT | `/api/v1/records/:id` | 更新病历（仅更新传入字段） |
| DELETE | `/api/v1/records/:id` | 删除病历并清理附件 |
| GET | `/api/v1/members/:id/timeline` | 病历时间线（按就诊日期倒序） |

病历支持扩展字段：`visit_type`、`medical_record_no`、`chief_complaint`、`present_illness`、`past_history`、`allergy_history`、`physical_exam`、`auxiliary_exam`、`diagnosis`、`treatment`、`advice`、`treatment_result`、`notes`，以及 6 项费用字段：`total_amount`、`insurance_payment`、`personal_account_payment`、`cash_payment`、`self_expense`、`self_pay`。

### 体检记录接口

| 方法 | 路径 | 说明 |
|---|---|---|
| POST | `/api/v1/members/:id/checkups` | 新增体检记录（可同时携带 `results` 指标结果数组） |
| GET | `/api/v1/members/:id/checkups` | 成员体检记录列表（含指标总数、异常数、附件数） |
| GET | `/api/v1/checkups/:id` | 体检详情（支持 `abnormal`、`category`、`keyword` 筛选） |
| PUT | `/api/v1/checkups/:id` | 更新体检记录基本信息 |
| DELETE | `/api/v1/checkups/:id` | 删除体检记录并清理结果与附件 |
| POST | `/api/v1/checkups/:id/results` | 新增单项指标结果 |
| PUT | `/api/v1/checkup-results/:id` | 更新单项指标结果并重新判定异常 |
| DELETE | `/api/v1/checkup-results/:id` | 删除单项指标结果 |
| GET | `/api/v1/checkup-indicators` | 全局体检指标字典 |
| PUT | `/api/v1/checkup-indicators/:id` | 更新指标字典 |
| GET | `/api/v1/members/:id/checkup-indicators` | 成员已有指标汇总 |
| GET | `/api/v1/members/:id/checkup-indicators/:indicator_id/history` | 指定指标的历史对比 |
| GET | `/api/v1/members/:id/checkup-results` | 成员跨年份全部体检结果 |
| POST | `/api/v1/checkups/:id/attachments` | 上传体检报告 PDF |
| GET | `/api/v1/checkup-attachments/:id/preview` | 页内预览体检 PDF |
| GET | `/api/v1/checkup-attachments/:id/download` | 下载体检 PDF |
| DELETE | `/api/v1/checkup-attachments/:id` | 删除体检附件并清理磁盘文件 |

异常判定规则：显式 `abnormal_flag` > 数值与 `reference_range` 闭区间比较 > 异常提示/箭头 > 文本关键词 > `unknown`。

### 附件接口

| 方法 | 路径 | 说明 |
|---|---|---|
| POST | `/api/v1/records/:id/attachments` | 上传附件，multipart 字段名 `files`（可多文件），可选 `category` |
| GET | `/api/v1/attachments/:id/preview` | 页内预览附件（`Content-Disposition: inline`） |
| GET | `/api/v1/attachments/:id/download` | 下载附件 |
| PUT | `/api/v1/attachments/:id/invoice-amount` | 记录或清除发票附件的发票金额（`invoice_amount`，仅 `invoice` 分类支持，允许为 `null` 清空） |
| DELETE | `/api/v1/attachments/:id` | 删除附件并清理磁盘文件 |

`category` 附件分类：`medical_record` 病历 / `invoice` 发票 / `fee_list` 费用清单 / `report` 检查检验报告 / `other` 其他（默认）。仅支持 `.jpg` / `.jpeg` / `.png` / `.webp` / `.pdf`，单文件不超过 `MAX_UPLOAD_MB`，单次最多 10 个文件，校验文件真实 MIME 类型。`invoice` 分类附件支持 `invoice_amount` 字段记录单张发票金额，前端在发票附件后提供金额输入框（修改失焦或回车后保存）。

### 其他

- `GET /healthz`：健康检查，返回 `{ "status": "ok" }`
- `GET /`：内置前端页面（未登录时显示登录页）

### curl 示例

```bash
# 登录并保存会话 Cookie（替换为你在 .env 中配置的账号密码）
curl -c /tmp/hm_cookies.txt -X POST http://localhost:8080/api/v1/auth/login \
  -H 'Content-Type: application/json' \
  -d '{"username":"your_username","password":"your_password"}'

# 创建成员
curl -b /tmp/hm_cookies.txt -X POST http://localhost:8080/api/v1/members \
  -H 'Content-Type: application/json' \
  -d '{"name":"张三","relation":"parent","gender":"male","birth_date":"1960-01-01","height_cm":170,"weight_kg":65,"blood_type":"A"}'

# 查看成员列表
curl -b /tmp/hm_cookies.txt http://localhost:8080/api/v1/members

# 新增病历
curl -b /tmp/hm_cookies.txt -X POST http://localhost:8080/api/v1/members/1/records \
  -H 'Content-Type: application/json' \
  -d '{"record_type":"outpatient","title":"常规复诊","visit_date":"2026-01-10","hospital":"示例医院","department":"内科","diagnosis":"上呼吸道感染"}'

# 上传附件
curl -b /tmp/hm_cookies.txt -X POST http://localhost:8080/api/v1/records/1/attachments \
  -F 'category=invoice' -F 'files=@./示例发票.jpg'

# 预览附件
curl -b /tmp/hm_cookies.txt http://localhost:8080/api/v1/attachments/1/preview
```

## 业务规则与校验

1. 成员 `name`、`relation` 必填；`relation` 仅允许约定枚举；`gender` 默认 `unknown`。
2. 病历 `record_type`、`title`、`visit_date` 必填；`record_type`、`visit_type` 仅允许约定枚举；`visit_type` 默认 `outpatient`。
3. `birth_date` 不晚于今天；`visit_date` 不晚于今天；`medical_record_no` 不超过 60 字符；费用字段为负数返回 400。
4. 身高 30~250 cm、体重 1~500 kg，超出范围返回 400。
5. 成员/病历/体检不存在返回 404；成员已删除时其病历、体检、附件均不可访问。
6. 分页默认 `page=1, page_size=20`，`page_size` 最大 100。
7. `start_date`、`end_date` 为闭区间；开始日期晚于结束日期返回 400。
8. 附件扩展名白名单 + 文件头真实 MIME 双校验；UUID 重命名；防路径穿越；删除病历时同步清理磁盘文件。
9. 统一错误响应，不向调用方暴露内部堆栈或 SQL 错误详情。
10. 列表、详情、更新、删除均自动过滤逻辑删除的数据。
11. 除登录接口与公开路径外全部接口要求登录；登录失败统一 401「账号或密码错误」。
12. 删除成员在前端需二次确认：弹窗内必须手动输入成员姓名完全一致后才能点击确认。
13. 附件预览仅支持图片与 PDF 内嵌展示，其他类型提示下载查看。
14. 体检 `exam_date`、`title` 必填；`exam_date` 不晚于今天；指标结果至少包含名称或 `indicator_code`。
15. 体检附件只接受 PDF（扩展名与真实 MIME 双校验），上传/删除均同步磁盘文件。

## 测试与验证

```bash
go vet ./...
go test ./... -count=1
go build ./...
bash scripts/smoke.sh
```

测试覆盖：

- 成员创建、必填与范围校验、局部更新、404、档案概览、软删除级联
- 病历创建、筛选、分页、时间线、扩展字段与费用字段校验、更新与删除
- 附件上传、分类、MIME 校验、下载、预览、删除及磁盘清理
- 登录鉴权、统一登录错误提示、Cookie 属性、登出、防爆破锁定
- 账号创建、重名冲突、改密、禁用/启用、删除及当前账号保护
- 体检记录生命周期、异常自动判定、自定义指标、筛选分页、历史趋势对比、PDF 附件与级联清理
- 登录防爆破窗口计数与锁定逻辑单元测试
- `scripts/smoke.sh` 端到端冒烟验证

## 设计说明与预留扩展

- 数据全部落在本地：`data/health.db` 与 `data/uploads/`，已在 `.gitignore` 中忽略。
- 所有账号共享同一套家庭成员与健康数据，不按账号做数据隔离；账号无角色/权限分级。
- 初始账号通过启动时读取环境变量幂等创建（`internal/database/seed.go`），已存在时不覆盖密码；会话保存在 `sessions` 表，服务重启后仍有效；防爆破计数保存在进程内存，重启后清空。
- 体检数据使用独立 4 张表：`checkup_exams`、`checkup_indicators`、`checkup_results`、`checkup_attachments`。
- `health_metrics` 表已建好但暂未提供接口，后续可扩展血压、血糖、体重、心率等指标记录与趋势图。
- 使用纯 Go SQLite 驱动，无需 CGO 与 Docker，跨平台编译即可运行。
