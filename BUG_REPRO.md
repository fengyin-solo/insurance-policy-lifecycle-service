# Bug

赔付外部提交失败后的状态不能正确续跑，扣款与完成通知也没有按流水号保持一次性。

# 触发

使用 `pay-policy-11` 发起赔付，让第一次 provider commit 失败，再用同一流水号重试并检查状态、扣款次数和完成事件。

# 错误信息

`retry_test.go:20: failed attempt status=paying debits=1 events=[pay-policy-11 pay-policy-11]`
