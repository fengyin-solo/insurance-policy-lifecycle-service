# Bug

取消一笔续保请求后，下一笔正常请求继承取消状态，也没有生成处理记录。

# 触发

先使用已经取消的 context 处理 `policy-timeout`，再使用正常 context 处理 `policy-normal`，最后读取处理记录。

# 错误信息

`context_isolation_test.go:20: second request inherited cancellation: context canceled`
