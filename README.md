# CampusGo

CampusGo 是一个基于 [go-nunu](https://github.com/go-nunu/nunu) 开发的开源学生管理系统，采用 **Gin + Casbin（RBAC）+ Vue3 + AntDesignVue + AntdvPro** 技术栈。

[![Deploy with Vercel](https://vercel.com/button)](https://vercel.com/new/clone?repository-url=https%3A%2F%2Fgithub.com%2Fischenyu%2FCampusGo&env=JWT_SECRET,DATABASE_URL,ADMIN_PASSWORD&envDescription=JWT_SECRET%20and%20DATABASE_URL%20are%20required%3B%20see%20README%20for%20details&envLink=https%3A%2F%2Fgithub.com%2Fischenyu%2FCampusGo%23%E9%83%A8%E7%BD%B2%E5%88%B0-vercel)

## 要求
要运行项目，您需要在系统上安装以下软件：

* Git
* Golang 1.27 或 更高版本
* NodeJS 22 或 更高版本

## 快速开始

```
# 1. clone项目
git clone https://github.com/ischenyu/CampusGo.git

# 2. 启动项目
cd nunu-layout-admin
go run cmd/server/main.go

# 3. 访问项目
浏览器访问：http://localhost:8000


超管账号：admin
超管密码：123456

普通用户账号：user
普通用户密码：123456
```
## 角色权限操作流程
当添加API接口或菜单时，需要手动添加权限策略。

1. 添加API接口（操作路径：权限模块->接口管理->添加API）
2. 添加前端菜单（操作路径：权限模块->菜单管理->添加菜单）
3. 添加权限策略（操作路径：权限模块->角色管理->添加角色/分配权限）


## 功能特性
- **权限管理**：基于 Casbin 实现 RBAC 角色权限控制，权限粒度支持接口和菜单控制。
- **多数据库支持**：支持 MySQL、Postgres、Sqlite 等数据库。
- **管理员管理**：支持管理员账号增删改查，密码加密存储。
- **JWT 认证**：支持 Token 认证，提供登录、登出功能。
- **前后端分离**：RESTful API 设计，支持前后端独立部署。
- **支持一键打包**：整站打包为一个可执行二进制文件。
- **防呆设计**：超管账号始终拥有所有菜单及API权限，防止误操作。
- **多班级学生管理**：班级、学生、扣分记录按班级隔离，不同班级管理员只能管理自己班级的学生。
- **学生信息导入**：支持 Excel 批量导入学生，自动创建班级（超管）、按学号更新或跳过。
- **扣分记录导出**：支持按班级、学生、日期筛选后导出 Excel。
- **批量扣分与统计报表**：批量选择学生扣分，按班级/日期查看排行、趋势与班级统计。
- **学部管理**：可创建学部，批量把班级划入不同学部；班级/学生/查课记录支持按学部筛选，查课模式支持按学部一键选中班级。
- **灵活查课**：默认晚自习查课之外，支持自定义查课（自定义名称），可记录每个班级的班级状况与备注；查课支持按类型筛选。
- **报表导出**：扣分记录与查课记录均支持导出 Excel 报表（查课报表含明细与按日期/类型汇总两个工作表）。
- **公开查询页**：无需登录即可访问 `/public/deductions` 查看最近 7 天扣分记录（每分钟自动刷新，电脑/手机自适应）；登录页提供入口。
- **账号安全设置**：个人设置支持真实修改密码、密保手机、备用邮箱、密保问题，以及基于 TOTP 的两步验证（MFA，登录时需输入动态验证码）。
- **班级自然排序**：班级管理表格、班级下拉、查课录入与查课记录均按班级数字顺序排列（如 高三(2)班 排在 高三(10)班 之前）。
- **批量删除**：学生列表、扣分记录、查课记录支持勾选后批量删除（学生有扣分记录时会跳过并提示原因，扣分记录删除后自动同步学生累计扣分）。
- **查课模式（晚自习）**：移动端全屏卡片逐个班级录入晚自习实到人数，记录写入数据库；完成页可一键复制报告（如「12月3日晚自习情况：高一(1)班：38人；」）。
- **查课记录**：按日期/班级筛选晚自习查课明细，查看应到/实到/缺勤与记录人，并可一键复制当日报告。
- **个人主页真实数据**：个人中心展示当前账号的角色、负责班级、学生数、扣分与晚自习统计，以及最近查课/扣分记录，不再使用模板假数据。
- **行为验证码登录**：基于 [go-captcha](https://github.com/wenlng/go-captcha) 的点选行为验证码，登录前需完成验证，兼容电脑与手机；可通过 `security.captcha.enabled` 开关。
- **个人 API 密钥**：每个账号可创建/吊销自己的 API 密钥（仅保存 SHA-256，明文只展示一次），通过请求头 `X-API-Key` 以本人身份调用接口，权限仍受 RBAC 限制。
- **学生周报任务**：内置每周任务（每周一 08:00，服务启动时补齐上次缺失报告）自动汇总晚自习出勤与扣分生成学生周报，支持手工生成、查看与一键复制。
- **数据总览**：仪表盘「数据总览」展示真实学生统计与服务器运行状态（CPU、内存、磁盘、进程、网络）。
- **APIGo 能力整合**：消息、卡密、客户端记录、IP 归属地、随机图片、系统信息、健康检查、Prometheus 指标等。
- **Vercel 部署**：检测到 Vercel 运行环境时自动改用环境变量配置（JWT、数据库、日志等），监听平台注入的 `PORT`，内置前端与后端一键部署。

> APIGo 功能与接口的完整对照说明见 [docs/APIGO_MIGRATION.md](docs/APIGO_MIGRATION.md)。



## 技术栈

### 后端技术栈
- **[go-nunu](https://github.com/go-nunu/nunu)** - 轻量级 Golang 脚手架
- **[Gin](https://github.com/gin-gonic/gin)** - 轻量级 Web 框架
- **[Casbin](https://github.com/casbin/casbin)** - 权限管理（RBAC）
- **[GORM](https://github.com/go-gorm/gorm)** - Golang ORM 框架
- **JWT** - 认证和授权
- **MySQL/Postgres/Sqlite** - 数据库支持

### 前端技术栈
- **[AntdvPro](https://github.com/antdv-pro/antdv-pro)** - 企业级中后台前端/设计解决方案
- **[Vue3](https://github.com/vuejs/)** - 渐进式 JavaScript 框架
- **[Vite](https://github.com/vitejs/vite)** - 极速构建工具



## 安装与运行

### 克隆项目
```bash
git clone https://github.com/ischenyu/CampusGo.git
cd nunu-layout-admin
```

### 后端启动
#### 配置修改
编辑 `config/local.yml` 并修改必要的配置信息。

#### 执行数据迁移，初始化项目数据（仅项目首次启动时执行）
```bash
go run cmd/migration/main.go
```

#### 运行后端服务
```bash
go run cmd/server/main.go
```

或者使用 `nunu run` 进行热加载开发：
```bash
nunu run
```

### 前端启动
```bash
cd web
npm install
npm run dev
```

### 访问地址
后端服务运行在 `http://localhost:8000`

前端服务运行在 `http://localhost:6678`


## 权限管理（RBAC）
本项目使用 **Casbin** 进行角色权限管理。

- **角色**：管理员、普通用户等
- **权限**：增删改查等操作权限
- **模型**：采用 `RBAC` 访问控制模型
- **存储**：权限策略存储于数据库

示例策略：

API接口
```
p, admin, api:/api/user, GET
p, admin, api:/api/user, POST
p, admin, api:/api/user, PUT
p, admin, api:/api/user, DELETE
p, user, api:/api/profile, GET
```
前端菜单
```
p, admin, menu:/users, read
p, user, menu:/admin/roles, read
```

## 多班级学生管理

学生管理模块位于左侧菜单「学生管理」下，包含学生列表、扣分记录、班级管理、统计报表、查课模式、查课记录、学生周报七个页面。

### 查课模式（晚自习）

- 入口：左侧菜单「学生管理 → 查课模式」。
- 选择查课日期与班级后点击「开始逐个录入」，进入全屏卡片录入界面：
  - 每个班级一屏，显示班级名称、应到人数、已录入状态；
  - 通过大号 `+ / -` 或数字键盘录入晚自习实到人数，支持「全员到齐」快捷操作与备注；
  - 左右滑动或点击「上一个 / 下一个」切换班级，最后一个班级点击「完成录入」提交。
- 班级选择与全屏卡片按班级名称中的数字自然排序（高三(2)班 → 高三(10)班），方便依次录入；
- 提交后数据写入 `study_attendances` 表（同一班级同一天重复录入会覆盖旧记录），并进入成功页面；
- 成功页面展示可一键复制的报告，格式为：`x月x日晚自习情况：x班：x人；`，例如：
  `12月3日晚自习情况：高一(1)班：38人；高一(2)班：40人；`
- 「查课记录」页面可按日期、班级查询明细（应到/实到/缺勤/备注/记录人），并支持一键复制当日报告。

### 迁移脚本说明

`go run cmd/migration/main.go` 现在是**非破坏性**迁移：只做补表、补列、补齐缺失的默认菜单/接口/角色权限，**不会删除或覆盖已有的用户、学生、班级、扣分、查课、周报等数据**，也不会重置任何账号密码；可重复执行。任何一步失败会立即以退出码 1 结束（不再挂起进程），便于查看具体报错。

此外，**服务启动时也会自动执行同样的同步逻辑**（补表/补列/补齐缺失的默认菜单、接口与角色权限，含 PostgreSQL 旧外键 `fk_classes_division` 的自动清理），因此升级部署时即使忘记执行迁移，新页面（如「学部管理」）也会自动出现在菜单中。启动日志中可见 `bootstrap sync success`。

### 公开扣分查询（免登录）

- 访问 `http://<host>:8000/public/deductions` 可直接查看最近 7 天的扣分记录（记录数、累计扣分、涉及班级、明细），页面每 60 秒自动刷新，登录页也有入口。
- 接口：`GET /v1/public/deductions?days=7`（无需登录，`days` 默认 7、最多 30，最多返回 500 条明细）。

### 灵活查课（晚自习 / 自定义）

- 查课模式页支持选择查课类型：
  - `晚自习（默认）`：报告格式保持 `10月31日晚自习情况：高三(1)班：3人；`；
  - `自定义查课`：填写查课名称（如“上午第二节课”），可为每个班级记录「班级状况」（正常/迟到/违纪等）与备注，报告格式为 `11月1日上午第二节课查课情况：高三(1)班：35人（正常）；`；
- 同一天可以分别录入晚自习和自定义查课，互不覆盖；
- 查课记录页支持按查课类型筛选，新增「查课类型」「班级状况」列，并支持「导出报表」。

### 学部管理

- 入口：「学生管理 → 学部管理」。
- 可创建/编辑/删除学部，其中「分配班级」可批量勾选班级划入指定学部；未勾选但原本属于该学部的班级会自动移出。
- 班级管理页支持按学部筛选与设置班级所属学部；学生列表、查课记录支持按学部筛选。
- 查课模式中班级按学部分组展示，支持「全选该学部」批量勾选，便于按学部快速录入。
- 学部删除前需先移出该学部下的所有班级。

### 账号安全与两步验证（MFA）

入口：「个人页 → 个人设置」，包含四个页签：

- **基础资料**：昵称、用户名、邮箱、手机号等真实资料。
- **账户密码**：校验当前密码后修改新密码（至少 6 位）。
- **密保设置**：密保手机、备用邮箱、密保问题与答案（答案使用 bcrypt 哈希存储，保存需验证当前密码）。
- **两步验证（MFA）**：基于 RFC 6238 的 TOTP（SHA1/6 位/30 秒），支持 Google Authenticator 等认证器 App。开启流程：生成密钥 → 在认证器中添加密钥或 otpauth 链接 → 输入动态验证码确认开启。开启后登录需在密码/验证码通过后输入 6 位动态验证码（登录流程使用短期 mfaToken 换取正式令牌）。

> 账号绑定（第三方账号）已移除。MFA 密钥存储在 `admin_users.mfa_secret`，仅用于本机校验。

### 行为验证码登录

- 登录页点击「登录」后弹出行为验证码：点击大图中与目标字符一致的位置，全部点完后确认验证，服务端校验通过再校验账号密码。
- 验证码 180 秒有效、一次性使用；错误或过期后自动重新获取。
- 后端实现见 `internal/service/captcha.go`（使用 `github.com/wenlng/go-captcha`），配置：

```yaml
security:
  captcha:
    enabled: true   # 本地调试可临时设为 false
    expire: 180     # 验证码有效期（秒）
```

### 个人 API 密钥

- 入口：「个人页 → API 密钥」。可创建带名称与有效期（30/90/180/365 天或永久）的密钥，明文只在创建时展示一次，可随时吊销。
- 数据库仅保存密钥的 SHA-256；服务端在 `middleware.StrictAuth` 中支持 `X-API-Key` 认证，等效于以密钥所属账号登录，接口权限仍受角色权限控制。
- 调用示例：

```bash
curl -H "X-API-Key: nunu_xxxxxxxxxxxx" http://127.0.0.1:8000/v1/menus
```

### 学生周报（每周任务）

- 入口：「学生管理 → 学生周报」，仅超级管理员可见。
- 任务：`internal/task/weekly_report.go` 每周一 08:00（服务器本地时区）自动生成上一周报告；服务启动时也会补生成缺失的上周报告；同一周期重复生成会覆盖更新。
- 报告内容：晚自习覆盖班级/实到/缺勤明细、扣分记录与班级统计、扣分较多学生、在校学生与班级数；页面支持查看结构化统计、复制报告全文、手动重新生成与删除。

### 常见问题：导入时提示「创建班级失败」

- 班级名称大小写/空格会先做去空格处理；同名班级已存在属正常情况，会直接复用。
- 若同名班级此前被**删除**过，系统会自动恢复该班级后再导入，不再报「创建班级失败」（历史版本会因唯一索引冲突失败）。
- 若仍失败，错误信息中会附带具体数据库原因，例如：
  - PostgreSQL：`duplicate key value violates unique constraint "classes_pkey"` → 执行 `scripts/fix_postgres_sequences.sql` 修复自增序列后重试；
  - MySQL：`Data too long for column 'name'` → 班级名称需不超过 100 个字符。

### 个人主页

「个人页 → 个人主页」展示当前登录账号的真实数据：昵称、用户名、角色、负责班级、学生总数、累计扣分、晚自习记录数、今日查课进度与最近查课/扣分记录，并提供「复制今日报告」快捷入口。

## 多班级学生管理

「仪表盘 → 数据总览」页面已替换原模板的静态分析页：

- 学生侧：学生总数、班级总数、扣分记录数、累计扣分、近期扣分趋势、扣分排行、班级统计；
- 服务器侧：主机/系统信息、CPU 与内存使用率、磁盘、进程、网络状态；
- 支持按日期范围筛选学生统计，并可单独刷新服务器信息。

### 数据隔离

- 超级管理员（ID=1）可管理所有班级。
- 其他管理员只能管理被分配班级（`admin_user_classes` 表）下的学生与扣分记录。
- 班级创建、修改、删除、分配班级管理员仅超级管理员可操作。

### 为班级管理员开通权限

1. 超管在「学生管理 → 班级管理」创建班级。
2. 在「权限模块 → 管理员账号」新增账号，并在「管理班级」中选择该账号可管理的班级。
3. 在「权限模块 → 角色管理」中给账号分配内置的「班级管理员」角色（`sid=2000`）。
4. 该账号登录后只显示学生管理菜单，且只能看到分配班级的数据。

### 导入学生

- 学生列表页点击「导入」，可先下载 Excel 模板。
- 表头：`班级`、`姓名`、`学号`、`性别`（姓名必填）。
- 导入模式：
  - `upsert`：按学号（或同班级姓名）匹配，存在则更新，不存在则新增；
  - `append`：已存在的学生跳过。
- 超管导入时，Excel 中的新班级会自动创建；班级管理员只能导入到自己被分配的班级。

### 导出与统计

- 学生列表、扣分记录均可按当前筛选条件导出 Excel。
- 统计报表支持按日期范围查看学生总数、记录数、累计扣分、扣分排行、趋势和班级统计。
- 批量扣分：在学生列表勾选多名学生后点击「批量扣分」，同一原因和分值会应用到所有选中学生。

> 完整的 APIGo 功能迁移对照与接口列表见 [docs/APIGO_MIGRATION.md](docs/APIGO_MIGRATION.md)。

## PostgreSQL 注意事项

如果使用 PostgreSQL，请注意以下两点（本项目已修复）：

1. **接口管理报错 `syntax error at or near "group"`**
   旧代码在查询 API 分组时使用了 MySQL 反引号。现已改为按数据库方言引用 `group` 列，更新代码并重启即可。

2. **旧库升级报 `insert or update on table "classes" violates foreign key constraint "fk_classes_division"`**
   旧版本迁移会给 `classes.division_id` 生成外键约束，而历史上未分配学部的班级值为 `0`（`divisions` 表中不存在 id=0），PostgreSQL 会拒绝。现已修复：
   - 迁移不再为 `classes.division_id` 创建外键约束（学部信息由仓储层手动关联），旧库可直接重新执行迁移；
   - 若你的 PostgreSQL 库里已经存在 `fk_classes_division` 约束（此前版本创建成功过），可执行
     `ALTER TABLE classes DROP CONSTRAINT IF EXISTS fk_classes_division;` 后再运行迁移。

3. **新增管理员/菜单/API 报主键冲突（如 `admin_users_pkey`）**
   初始化迁移使用了显式 ID，PostgreSQL 序列不会自动推进。可以二选一修复：

   ```bash
   # 方式一：只修复序列，不删除任何业务数据（推荐）
   psql -h <host> -U <user> -d <database> -f scripts/fix_postgres_sequences.sql

   # 方式二：重新执行初始化迁移（会重建账号、角色、菜单、API、班级分配）
   go run cmd/migration/main.go -conf config/prod.yml
   ```

## 部署到 Vercel

项目已内置 Vercel 部署支持：Vercel 会识别根目录的 `go.mod` 与 `cmd/server/main.go`，以 Go HTTP 服务方式启动。程序检测到 `VERCEL` 环境变量后，会**自动改为从环境变量读取配置**（不再读取 `config/*.yml`），并监听平台注入的 `PORT`。

> 仓库根目录的 `vercel.json` 已配置 `"framework": "go"`。构建时会先构建 `web/` 前端，再编译 Go 服务，前端静态资源通过 `go:embed` 打入二进制，因此不需要单独部署前端。

也可以直接点击上方的 **Deploy with Vercel** 按钮，按提示填写 `JWT_SECRET`、`DATABASE_URL` 等环境变量后部署。

### 1. 准备数据库（生产环境必需）

Vercel 的运行目录不可持久化，实例重启后 SQLite 数据会丢失。生产环境请使用托管数据库：

- PostgreSQL（推荐）：Vercel Postgres、Neon、Supabase 等；
- MySQL：通过 `DB_DRIVER=mysql` + `DB_DSN` 配置。

### 2. 导入项目

在 Vercel Dashboard → **Add New → Project** 导入本仓库即可。框架会自动识别为 Go（若项目设置中曾手动指定过其他框架，请改为 Go 或保持默认由 `vercel.json` 生效）；**Root Directory 必须保持仓库根目录**（不要填 `web`），Build Command 也不要手动覆盖（`vercel.json` 已处理）。

### 3. 配置环境变量

在 Vercel 项目 **Settings → Environment Variables** 中至少配置：

| 变量 | 必填 | 说明 |
| --- | --- | --- |
| `JWT_SECRET` | 是 | 登录令牌签名密钥，使用足够长的随机字符串，例如 `openssl rand -hex 32` |
| `DATABASE_URL` | 生产环境是 | PostgreSQL 连接串。也兼容 `POSTGRES_URL`、`POSTGRES_PRISMA_URL`、`POSTGRES_URL_NON_POOLING`、`DB_DSN`；使用 Vercel Postgres 集成时会自动注入 `POSTGRES_URL`，程序优先使用池化连接 |
| `ADMIN_PASSWORD` | 否 | 首次部署时 `admin` / `user` 账号的初始密码，不设置则为 `123456`，登录后请立即修改 |
| `BOOTSTRAP_ENABLED` | 否 | 启动时自动补表、补默认菜单/权限与初始账号，默认 `true`；数据库初始化完成后可设为 `false` 加快冷启动 |
| `APP_CONF` | 否 | 设为 `env` 可强制使用环境变量模式；通常无需设置，程序检测到 Vercel 会自动切换 |
| `CAPTCHA_ENABLED` | 否 | 是否启用登录行为验证码，默认 `true`。验证码保存在进程内存，多实例下如遇偶发校验失败可设为 `false` |
| `DB_DRIVER` / `DB_DSN` | 否 | 手动指定数据库驱动与 DSN，优先级高于 `DATABASE_URL` |
| `DB_MAX_OPEN_CONNS` / `DB_MAX_IDLE_CONNS` | 否 | 连接池大小；Vercel 默认 `5` / `2` |
| `LOG_LEVEL` / `LOG_ENCODING` / `LOG_FILE` | 否 | 日志配置；Vercel 上默认输出 JSON 到 `/tmp/campusgo/logs/server.log` |
| `TZ` | 否 | 容器时区；Vercel 默认 UTC，国内部署建议设为 `Asia/Shanghai`（影响周报定时任务与日期统计） |
| `SONYFLAKE_MACHINE_ID` | 否 | sonyflake 实例 ID（0–65535）；Vercel 无私有 IP 时默认随机生成，一般无需设置 |
| `S3_*` / `GEOIP_MMDB_PATH` | 否 | 可选能力，按需配置 |

完整的变量列表与示例见仓库根目录的 [`.env.example`](.env.example)。

> 生产环境（`VERCEL_ENV=production`）若没有配置持久化数据库，程序会拒绝启动并给出提示；仅用于演示时可设置 `ALLOW_EPHEMERAL_DB=1` 使用 `/tmp` 下的临时 SQLite（重启后数据丢失）。

### 4. 首次部署

首次启动（冷启动）会自动执行幂等初始化：建表、补齐默认菜单/接口/RBAC 权限，并在账号不存在时创建默认账号。

- 默认账号：`admin` / `ADMIN_PASSWORD`（未设置则为 `123456`）；
- 普通账号：`user` / 同上；
- 登录后请立即在「个人设置」修改密码。

初始化完成后，如需加快冷启动，可将 `BOOTSTRAP_ENABLED=false`（新增菜单/接口的升级仍需临时开启或执行迁移）。

### 5. 本地验证 Vercel 模式

无需连接 Vercel 也能在本地验证环境变量模式：

```bash
cp .env.example .env.local      # 填写 JWT_SECRET、DATABASE_URL 等
set -a && source .env.local && set +a   # 或手动 export

APP_CONF=env VERCEL=1 PORT=8000 go run ./cmd/server
```

`APP_CONF=env` 表示强制从环境变量读取配置；`VERCEL=1` 用于模拟 Vercel 的端口/主机/日志路径处理。

只使用临时 SQLite 快速验证时，可注释掉 `DATABASE_URL` 并设置 `ALLOW_EPHEMERAL_DB=1`（或 `APP_ENV=preview`）；生产环境不要这样使用。

### 6. 注意事项

- **数据持久化**：不要把 Vercel 的 `/tmp` SQLite 用于生产数据；请配置 `DATABASE_URL`。
- **日志**：Vercel 运行目录只读，日志自动写入 `/tmp/campusgo/logs/`；也可通过 `LOG_FILE` 指定其他可写路径。
- **缓存/实例**：登录验证码、每周周报定时任务依赖单进程内存/常驻进程，在 Vercel 多实例或休眠场景下可能不稳定；可在页面手动生成周报，必要时关闭验证码。
- **GeoIP**：Vercel 默认只部署编译后的二进制，`data/GeoLite2-City.mmdb` 不会自动包含；如确需该能力，请在 `vercel.json` 中配置 `includeFiles` 将文件打包，或改用外部 IP 归属地接口。
- **首次构建**：Vercel 构建会执行 `npm ci` 与前端打包，首次部署耗时较长，属正常现象。
- **请求体大小**：Vercel 对函数请求体有大小限制（约 4.5MB），批量导入 Excel 时请控制文件大小。
- **系统环境变量**：Vercel 的 `VERCEL` / `VERCEL_ENV` 需要在项目设置中开启 System Environment Variables 才会注入。即使未开启，程序在找不到 `config/*.yml` 时也会自动回退到环境变量模式；也可显式设置 `APP_CONF=env` 强制启用。

### 常见问题：`No Go entrypoint found`

如果 Vercel 构建报：

```text
No Go entrypoint found. Expected one of: main.go, cmd/api/main.go, cmd/server/main.go
```

请按顺序检查：

1. **Root Directory 是否为仓库根目录**：Vercel 项目设置中的 Root Directory 必须为空或 `/`，不要设置为 `web`。
2. **Go 服务目录是否真的被提交**：
   ```bash
   git ls-files cmd/server internal/server pkg/server
   ```
   正常应能看到 `cmd/server/main.go`、`internal/server/*.go`、`pkg/server/*.go`。如果输出为空，说明这些目录被旧版 `.gitignore` 的 `server` 规则误忽略了（该规则会匹配任意层级的 `server` 目录，而不只是根目录的编译产物）。
3. **修复 `.gitignore` 并重新加入文件**：
   本项目已将规则从 `server` 改为 `/server`，并补充 `/bin/`。在你的部署仓库根目录执行：
   ```bash
   git add .gitignore
   git add -f cmd/server internal/server pkg/server
   git commit -m "fix: track Go server packages for Vercel"
   git push
   ```
   如果这些目录在磁盘上也不存在，请从原始 CampusGo 项目复制 `cmd/server`、`internal/server`、`pkg/server` 三个目录（它们都是后端必需代码）。
   然后确认 `git ls-files cmd/server internal/server pkg/server` 有输出。
4. **确认 `vercel.json` 已提交**：
   ```bash
   git ls-files vercel.json
   ```
   该文件负责“先构建前端、再编译 Go 服务”；如果缺失，Vercel 会直接执行 `go build`，而 `web/dist` 尚未生成，仍会失败。
5. 在 Vercel 重新部署。

> 说明：`.gitignore` 的 `server` 规则本意是忽略根目录编译出的 `server` 二进制，但在新建仓库时会把 `cmd/server`、`internal/server`、`pkg/server` 一并忽略，这是本次构建失败的原因。现已锚定为 `/server`、`/main`、`/bin/`、`/release/`。

### 常见问题：`panic: sonyflake not created`

Vercel/Serverless 容器通常没有私有网卡，sonyflake 默认的 MachineID 获取失败，导致 `NewSid()` panic。现已修复：`pkg/sid` 会优先读取 `SONYFLAKE_MACHINE_ID`（0–65535），未设置时生成随机 16 位 MachineID。若仍出现该错误，请确认部署的是包含该修复的最新 `main` 分支。

### 常见问题：`error obtaining VCS status: exit status 128`

Vercel 会根据 `.vercelignore` 删除 `.git` 内容，而 Go 默认会把 VCS 信息写入二进制；当 `.git` 不完整时会报：

```text
error obtaining VCS status: exit status 128
	Use -buildvcs=false to disable VCS stamping.
```

项目的 `vercel.json` 已在 `go build` 中加入 `-buildvcs=false`，可避免该问题。如果部署仓库仍报此错，请确认其 `vercel.json` 的 `buildCommand` 包含该参数：

```json
{
  "$schema": "https://openapi.vercel.sh/vercel.json",
  "framework": "go",
  "buildCommand": "cd web && HUSKY=0 npm ci --include=dev --no-audit --no-fund && npm run build && cd .. && CGO_ENABLED=0 go build -buildvcs=false -trimpath -ldflags \"-s -w\" -o \"${VERCEL_OUTPUT_FILE:-server}\" ./cmd/server"
}
```


## GitHub Actions 自动发布

仓库内置 `.github/workflows/release.yml`，自动构建 **Linux / Windows / macOS** 可执行文件并发布 Release：

- **打标签发布**：推送 `v*` 标签即自动构建并创建 Release
  ```bash
  git tag v1.0.0
  git push origin v1.0.0
  ```
- **手动触发**：Actions → `Build and Release` → Run workflow
  - 填写 `version`（如 `v1.0.0`）会同时创建 Release；留空则只产出构建产物（可下载 Actions artifacts）

产物平台：`linux/amd64`、`linux/arm64`、`windows/amd64`、`darwin/amd64`、`darwin/arm64`。
每个压缩包包含：

- `nunu-admin`：主服务（已内嵌前端，无需额外部署静态文件）
- `nunu-migrate`：初始化工具（首次部署创建默认账号/菜单/权限，幂等且不会覆盖已有数据）
- `config/local.yml`、`README.txt`、`fix_postgres_sequences.sql`

## 打包部署
```
cd web
npm run build

cd ../
go build -o server cmd/server/main.go
./server

访问：http://127.0.0.1:8000/
```


注意：上面的方法会将服务端和前端的静态资源一起打包到可执行二进制程序中。

如果不需要Golang来渲染前端，可以采用Nginx等反向代理工具将前端静态资源部署到Nginx上。


## 许可证
本项目基于 **MIT License** 开源，欢迎贡献！

