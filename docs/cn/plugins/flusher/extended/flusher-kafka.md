# Kafka

## 简介

旧版 Go 插件 `flusher_kafka` 已移除。新配置请使用 [`flusher_kafka_v2`](flusher-kafka-v2.md)，纯原生流水线还可以使用 [`flusher_kafka_native`](../native/flusher-kafka.md)。

## 版本

[已移除](../../stability-level.md)。迁移时先按目标插件的示例重新配置 Broker、Topic、序列化格式、分区策略和认证参数。在测试 Topic 中检查消息内容、消息键和分区分布，再切换生产配置。仅替换 `Type` 可能使原参数失效。
