# 保险保单（insurance）

保险业务系统：险种、投保人、保单、受益人、缴费与理赔管理；保单与理赔双状态机，附带 API 鉴权、限流中间件与整体导出。

纯 Go 标准库实现（`net/http` + 标准库），零第三方依赖，内存存储。

## 运行

```bash
go run ./cmd/server
# 或
go build -o server ./cmd/server && ./server
```

环境变量：

| 变量 | 默认值 | 说明 |
|------|--------|------|
| `PORT` | `8080` | 监听端口 |
| `ADDR` | `:8080` | 完整监听地址（覆盖 PORT） |
| `MAX_PAGE_SIZE` | `100` | 分页最大条数 |
| `LOG_LEVEL` | `info` | 日志级别（debug/info/warn/error） |
| `AUTH_TOKEN` | （空） | API 鉴权 Token，请求头 `Authorization: Bearer <token>`，留空则关闭鉴权 |

## API 一览

| 方法 路径 | 说明 |
|-----------|------|
| `POST /api/products` | 创建险种 |
| `GET /api/products` | 分页查询险种列表 |
| `GET /api/products/{id}` | 查询单个险种 |
| `PUT /api/products/{id}` | 更新险种 |
| `DELETE /api/products/{id}` | 删除险种 |
| `POST /api/policyholders` | 创建投保人 |
| `GET /api/policyholders` | 分页查询投保人列表 |
| `GET /api/policyholders/{id}` | 查询单个投保人 |
| `PUT /api/policyholders/{id}` | 更新投保人 |
| `DELETE /api/policyholders/{id}` | 删除投保人 |
| `POST /api/policies` | 创建保单 |
| `GET /api/policies` | 分页查询保单列表 |
| `GET /api/policies/{id}` | 查询单个保单 |
| `PUT /api/policies/{id}` | 更新保单 |
| `DELETE /api/policies/{id}` | 删除保单 |
| `POST /api/policies/{id}/transition` | 保单状态流转 |
| `POST /api/beneficiaries` | 创建受益人 |
| `GET /api/beneficiaries` | 分页查询受益人列表 |
| `GET /api/beneficiaries/{id}` | 查询单个受益人 |
| `PUT /api/beneficiaries/{id}` | 更新受益人 |
| `DELETE /api/beneficiaries/{id}` | 删除受益人 |
| `POST /api/payments` | 创建缴费 |
| `GET /api/payments` | 分页查询缴费列表 |
| `GET /api/payments/{id}` | 查询单个缴费 |
| `PUT /api/payments/{id}` | 更新缴费 |
| `DELETE /api/payments/{id}` | 删除缴费 |
| `POST /api/claims` | 创建理赔 |
| `GET /api/claims` | 分页查询理赔列表 |
| `GET /api/claims/{id}` | 查询单个理赔 |
| `PUT /api/claims/{id}` | 更新理赔 |
| `DELETE /api/claims/{id}` | 删除理赔 |
| `POST /api/claims/{id}/transition` | 理赔状态流转 |
| `POST /api/claims/{id}/transition` | 理赔状态流转（联动保单） |
| `POST /api/policies/{id}/pay` | 保单缴费 |
| `GET /api/reports/policies` | 保单统计报表 |
| `GET /api/export/summary` | 整体导出摘要 |

统一响应结构：`{"code":0,"message":"ok","data":...}`；错误时 `code` 非 0 且 `message` 说明原因。

## 目录结构

```
origin/
├── cmd/server/        # 入口
├── internal/
│   ├── app/           # 依赖装配
│   ├── config/        # 环境变量配置
│   ├── model/         # 领域模型
│   ├── store/         # 数据访问（内存实现）
│   ├── service/       # 业务逻辑
│   └── handler/       # HTTP 处理器
└── pkg/
    ├── httpx/         # 统一响应与分页
    ├── idgen/         # ID 生成
    └── logger/        # 分级日志
```
