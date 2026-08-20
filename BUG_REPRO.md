# Bug

空通知地址引发 panic 后仍写入送达回执，补全邮箱后的有效重试被回执缓存跳过。

# 触发

先对 `policy-7` 使用空地址通知，再检查回执并用有效邮箱重试。

# 错误信息

`typed_nil_test.go:17: failed notification left a delivered receipt`
