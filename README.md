# 密钥管理服务（Secrets Vault）

纯 Go 标准库实现的服务端密钥托管与访问控制服务，零第三方依赖。提供密钥全生命周期管理、版本化轮换、访问策略授权与完整审计追踪。

## 功能特性

- **密钥管理**：创建/查询/更新/删除，按命名空间 + 名称保证唯一，支持 `api_key` / `token` / `password` / `certificate` 四类。
- **状态机**：密钥状态 `active → rotating → active`（轮换）、`active ↔ disabled`、`→ revoked`（终态）；授权 `active → revoked`。
- **版本化轮换**：启动轮换 → 生成新版本并递增版本号 → 完成轮换，自动记录轮换策略的下次轮换时间。
- **轮换策略**：每密钥最多一条，支持周期 + 自动轮换开关，自动计算下次轮换时间。
- **访问策略**：角色 + 动作授权，支持 `allow` / `deny`，`deny` 优先；提供权限评估接口。
- **授权记录**：密钥访问授权，支持过期时间与撤销。
- **审计日志**：记录所有敏感操作（创建/更新/轮换/吊销/授权）。
- **统计看板**：总览（各类状态计数、待轮换数）、按命名空间/类型维度统计、待轮换明细。

## 目录结构

```
origin/
├── cmd/server/main.go        # 入口：配置加载、依赖装配、优雅关闭
├── internal/
│   ├── app/app.go            # 依赖装配 store -> service -> handler
│   ├── config/config.go      # 环境变量配置
│   ├── model/                # 领域模型 + 校验 + 状态机 + 筛选
│   ├── store/                # Store 接口 + 内存实现
│   ├── service/              # 业务逻辑 + 统计
│   └── handler/              # 路由 + 处理器 + 中间件
└── pkg/
    ├── httpx/                # 统一响应、分页、JSON 解析
    ├── idgen/                # Hex ID + base62 短码
    └── logger/               # 分级日志
```

## 运行

```bash
cd origin
go run ./cmd/server
# 默认监听 :8080，可用 PORT / ADDR / MAX_PAGE_SIZE / LOG_LEVEL 环境变量覆盖
```

## API 一览

| 方法 | 路径 | 说明 |
|------|------|------|
| POST | `/api/secrets` | 创建密钥 |
| GET | `/api/secrets` | 分页列表（namespace/type/status/keyword 筛选） |
| GET | `/api/secrets/{id}` | 密钥详情 |
| PUT | `/api/secrets/{id}` | 更新密钥基础信息 |
| DELETE | `/api/secrets/{id}` | 删除密钥 |
| POST | `/api/secrets/{id}/rotate` | 启动轮换 |
| POST | `/api/secrets/{id}/rotate/complete` | 完成轮换（提交新值） |
| POST | `/api/secrets/{id}/disable` | 停用 |
| POST | `/api/secrets/{id}/enable` | 启用 |
| POST | `/api/secrets/{id}/revoke` | 吊销 |
| GET | `/api/secrets/{id}/versions` | 密钥版本列表 |
| GET | `/api/versions/{id}` | 版本详情 |
| POST | `/api/rotation-policies` | 创建轮换策略 |
| GET | `/api/rotation-policies` | 策略列表 |
| GET | `/api/rotation-policies/{id}` | 策略详情 |
| PUT | `/api/rotation-policies/{id}` | 更新策略 |
| DELETE | `/api/rotation-policies/{id}` | 删除策略 |
| POST | `/api/access-policies` | 创建访问策略 |
| GET | `/api/access-policies` | 策略列表 |
| GET | `/api/access-policies/{id}` | 策略详情 |
| PUT | `/api/access-policies/{id}` | 更新策略 |
| DELETE | `/api/access-policies/{id}` | 删除策略 |
| POST | `/api/access-policies/evaluate` | 权限评估 |
| POST | `/api/audit-logs` | 写入审计日志 |
| GET | `/api/audit-logs` | 审计日志列表（多条件筛选） |
| GET | `/api/audit-logs/{id}` | 日志详情 |
| POST | `/api/grants` | 创建授权 |
| GET | `/api/grants` | 授权列表 |
| GET | `/api/grants/{id}` | 授权详情 |
| POST | `/api/grants/{id}/revoke` | 撤销授权 |
| DELETE | `/api/grants/{id}` | 删除授权 |
| GET | `/api/stats/overview` | 总览统计 |
| GET | `/api/stats/namespaces` | 命名空间维度统计 |
| GET | `/api/stats/types` | 类型维度统计 |
| GET | `/api/stats/rotation-due` | 待轮换密钥明细 |

统一响应结构：`{"code":0,"message":"ok","data":...}`；校验错误 400、不存在 404、冲突 409、其它 500。

## 冒烟测试示例

```bash
# 创建密钥
curl -X POST localhost:8080/api/secrets -d '{"name":"db-pwd","namespace":"prod","type":"password"}'
# 启动轮换 -> 完成轮换
curl -X POST localhost:8080/api/secrets/{id}/rotate
curl -X POST localhost:8080/api/secrets/{id}/rotate/complete -d '{"value":"new-secret","note":"定期轮换"}'
# 总览
curl localhost:8080/api/stats/overview
```
