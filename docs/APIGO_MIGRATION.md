# APIGo 功能迁移说明

本次迁移将 `APIGo-main` 中的全部业务能力整合进 `nunu-layout-admin`（CampusGo），并在此基础上新增了「多班级学生管理」模块。

## 1. 功能对照

| APIGo 功能 | APIGo 接口 | 迁移后接口 | 说明 |
| --- | --- | --- | --- |
| 健康检查 | `GET /api/v1/healthCheck` | `GET /healthCheck` | 同时提供 `HEAD`，直接探测数据库连接 |
| IP 归属地 | `GET /api/v1/ip` | `GET /v1/tools/ip` | 需配置 `data.geoip.mmdb_path` 指向 GeoLite2-City.mmdb |
| 随机图片 | `GET /api/v1/columbina` | `GET /v1/tools/random-image` | 需配置 `data.s3.*`，未配置时返回 503 |
| 系统信息 | `GET /api/v1/system/info/:number` | `GET /v1/tools/system-info` | 使用 JWT + RBAC 鉴权 |
| 修改密码 | `PUT /api/v1/user/password/:number` | `PUT /v1/admin/password` | 校验原密码后修改当前登录账号 |
| 消息新增 | `POST /api/v1/message/:number` | `POST /v1/message` | 消息归属当前登录管理员 |
| 消息列表 | `GET /api/v1/message/:number` | `GET /v1/message` | 游标分页，支持加载更多 |
| 消息删除 | `DELETE /api/v1/message/:number` | `DELETE /v1/message` | 只能删除自己的消息 |
| 卡密生成 | `POST /api/v1/pinCode/add` | `POST /v1/pinCode/add` | 生成数量 1~1000 |
| 卡密激活 | `POST /api/v1/pinCode/active` | `POST /v1/pinCode/active` | 公开接口 |
| 卡密列表 | 无 | `GET /v1/pinCode/list` | 为管理界面新增 |
| 客户端记录创建 | `POST /api/v1/client/new` | `POST /v1/client/new` | 返回 `requestId` |
| 客户端记录关闭 | `POST /api/v1/client/close` | `POST /v1/client/close` | 公开接口 |
| 扣分记录列表 | `GET /api/v1/deductions` | `GET /v1/student/deductions` | 增加班级/学生/日期筛选 |
| 学生列表 | `GET /api/v1/students` | `GET /v1/student/students` | 增加班级隔离 |
| 新增扣分 | `POST /api/v1/deductions` | `POST /v1/student/deduction` | 操作人自动记录当前登录账号 |
| 批量扣分 | `POST /api/v1/deductions/batch` | `POST /v1/student/deduction/batch` | 支持同一原因批量扣分 |
| 删除扣分 | `DELETE /api/v1/deductions/:id` | `DELETE /v1/student/deduction?id=` | 同步回退学生累计扣分 |
| 导出扣分 | `GET /api/v1/deductions/export` | `GET /v1/student/deduction/export` | 导出班级、学号、姓名等完整字段 |
| 扣分统计 | `GET /api/v1/deductions/statistics` | `GET /v1/student/statistics` | 支持按班级范围与日期统计 |
| Prometheus 指标 | `GET /metrics` | `GET /metrics` | 保留 |
| Swagger | `/apidocs/swagger/*any` | `/swagger/*any` | 使用 CampusGo 自带 Swagger |
| Redis 用户缓存 | 内部实现 | 未迁移 | CampusGo 使用 JWT，不再需要按号码缓存用户 |
| Pyroscope 性能分析 | 可选启动 | 未迁移 | 仅为开发期性能分析工具，不影响业务功能 |

## 2. 鉴权方式变化

APIGo 使用 `Authentic` + `UserNumber` 请求头，并在用户表中保存 `student_manage` 权限位。
迁移后统一使用 CampusGo 的 **JWT + Casbin RBAC**：

- 登录：`POST /v1/login` 获取 `accessToken`，请求头 `Authorization: <token>`。
- 接口权限：Casbin 策略中的 `api:/v1/...`。
- 菜单权限：Casbin 策略中的 `menu:/...`。
- 超级管理员（ID=1）拥有全部菜单和接口权限。

原 `student_manage` 权限位由「班级管理员」角色（`sid=2000`）替代，并通过 `admin_user_classes` 表分配可管理的班级。

## 3. 多班级数据隔离

新增数据表：

| 表 | 说明 |
| --- | --- |
| `classes` | 班级信息 |
| `students` | 学生信息，含 `class_id`、学号、累计扣分 |
| `deduction_records` | 扣分记录，含 `class_id`、操作人、操作人 ID |
| `admin_user_classes` | 管理员与班级的多对多关系 |

隔离规则：

1. 超级管理员（ID=1）可查看和操作所有班级。
2. 普通管理员只能查看/操作 `admin_user_classes` 中分配给自己的班级。
3. 所有班级、学生、扣分记录、统计、导出接口都会在服务层校验班级范围。
4. 班级的创建、修改、删除、管理员分配仅超级管理员可执行。

推荐配置流程：

1. 超级管理员在「学生管理 → 班级管理」中创建班级。
2. 在「权限模块 → 管理员账号」中创建班级管理员账号，并为其勾选「管理班级」。
3. 在「权限模块 → 角色管理」中给该账号分配「班级管理员」角色（该角色已内置学生管理菜单与接口权限）。
4. 班级管理员登录后，只能看到自己被分配的班级与学生。

## 4. 学生导入 / 记录导出

### 导入学生

- 页面：学生管理 → 学生列表 → 导入。
- 接口：`POST /v1/student/student/import`，`multipart/form-data`。
- 字段：`file`（.xlsx）、`classId`（可选，指定后忽略 Excel 班级列）、`mode`（`upsert` / `append`）。
- 表头：`班级`、`姓名`、`学号`、`性别`；其中「姓名」必填。
- `upsert`：按学号（或同班级姓名）匹配，存在则更新，不存在则新增。
- `append`：已存在的学生跳过。
- 超级管理员导入时，Excel 中不存在的班级会自动创建；班级管理员只能导入到自己被分配的班级。
- 模板下载：`GET /v1/student/student/import/template`。

### 导出记录

- 扣分记录：`GET /v1/student/deduction/export?classId=&studentId=&keyword=&startDate=&endDate=`。
- 学生列表：`GET /v1/student/student/export?classId=&keyword=`。
- 导出内容受当前账号的班级范围限制。

## 5. 配置项

`config/local.yml` / `config/prod.yml` 新增：

```yaml
security:
  limiter:
    enabled: false        # 是否开启全局限流
    rate: 20              # 每秒请求数

data:
  geoip:
    mmdb_path: ./data/GeoLite2-City.mmdb
  s3:
    endpoint: ""
    access_point: ""
    access_key: ""
    secret_key: ""
    bucket: ""
    region: ""
    disable_ssl: false
```

- GeoIP 与 S3 均为可选能力，未配置时服务照常启动，相关接口返回明确的错误信息。
- Redis 配置保留，但当前业务未强依赖 Redis。

## 6. 迁移命令与数据保留

升级后需要重新执行一次初始化迁移（会重建管理员、角色、菜单、API 权限策略）：

```bash
go run cmd/migration/main.go
```

迁移行为说明：

- 重建：`admin_users`、`roles`、`menu`、`api`、Casbin 策略、`admin_user_classes`、`messages`。
- 保留：`classes`、`students`、`deduction_records`、`pin_codes`、`starters` 等业务数据。
- 迁移完成后默认账号仍是 `admin / 123456`、`user / 123456`，请及时修改密码。

## 7. PostgreSQL 兼容性修复

- API 分组列 `group` 为 PostgreSQL 保留字，已按数据库方言引用（MySQL 反引号 / PostgreSQL 双引号 / SQL Server 方括号）。
- 初始化时显式写入 ID（`admin_users`、`menu`、`api` 等）会导致 PostgreSQL 自增序列未推进，进而出现 `admin_users_pkey` 等主键冲突。
  迁移程序结束时会自动重置相关序列；已有数据库也可执行 `scripts/fix_postgres_sequences.sql` 修复，不会删除业务数据。
- 趋势统计日期已统一格式化为 `YYYY-MM-DD`，避免 PostgreSQL 返回带时区的时间字符串。

## 8. 前端页面

| 菜单 | 路径 | 页面 |
| --- | --- | --- |
| 仪表盘 → 数据总览 | `/dashboard/analysis` | 真实学生统计 + 服务器状态（替换原模板静态分析页） |
| 学生管理 → 学生列表 | `/student/students` | 学生增删改查、批量扣分、导入/导出 |
| 学生管理 → 扣分记录 | `/student/deductions` | 记录筛选、新增扣分、删除、导出 |
| 学生管理 → 班级管理 | `/student/class` | 班级增删改查、分配班级管理员 |
| 学生管理 → 统计报表 | `/student/statistics` | 学生数/记录数/扣分、排行、趋势、班级统计 |
| 系统工具 → 系统信息 | `/tools/system` | CPU/内存/磁盘/进程信息 |
| 系统工具 → 消息管理 | `/tools/message` | 消息新增、游标分页、删除 |
| 系统工具 → 卡密管理 | `/tools/pincode` | 卡密生成、列表、激活、复制 |
