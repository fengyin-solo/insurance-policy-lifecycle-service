# Bug

解析缓冲的切片所有权跨请求逃逸，第二批导入会覆盖第一批缓存和尚未刷新的导出内容。

# 触发

先导入 `policy-a` 的 Alice、Bob，再导入 `policy-b` 的 Carol、Dave，之后读取首单缓存并刷新导出队列。

# 错误信息

`ownership_test.go:17: first cache entry changed after second import: [Carol Dave]`
