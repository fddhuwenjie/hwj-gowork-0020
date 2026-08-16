# HTTP 接口

服务使用 JSON 请求和响应，默认监听 `:8080`。

| 方法 | 路径 | 说明 |
| --- | --- | --- |
| POST | `/tiles` | 登记瓦件 |
| POST | `/defects` | 记录瓦件病害 |
| POST | `/workers` | 登记修配人员 |
| POST | `/batches` | 创建修配批次 |
| POST | `/batches/{id}/tiles` | 向批次分配瓦件 |
| POST | `/batches/{id}/process` | 记录工序结果 |
| GET | `/batches/{id}/pending` | 查询等待验收的瓦件 |
| POST | `/batches/{id}/close` | 关闭全部验收合格的批次 |

工序依次使用 `cleaning`、`repair`、`maintenance`、`acceptance`，结果使用 `success` 或 `failure`。只有验收工序允许失败。
