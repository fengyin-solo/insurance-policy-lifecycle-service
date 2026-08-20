# Bug

首次预留冲突被内部重试掩盖为成功，同时预留和审计副作用没有按事务失败回滚。

# 触发

让存储首次对 `policy-9` 返回冲突，提交后检查错误、预留数量和审计，再发起第二次提交。

# 错误信息

`transaction_test.go:15: first submit should expose conflict, got <nil>`
