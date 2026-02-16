日志搜集文档
========
added by yh @ 2025/9/11 10:32

这里我们用 - ClickHouse 
https://github.com/ClickHouse/ClickHouse
来解决海量日志的存储和查询
https://github.com/ClickHouse/clickhouse-go 是 ClickHouse 官方提供的适用于 Golang 的 SQL 数据库客户端。
在游戏服务器中的典型使用场景：
1. 日志与事件数据存储
游戏过程中会产生海量日志：
玩家登录/登出日志
金币/道具变化日志
战斗日志
错误/异常日志
传统 MySQL 在写入和查询亿级数据时会很吃力，而 ClickHouse 可以高效地写入并支持 秒级分析。
👉 用途：快速统计「某天多少人充值」「某个副本打了多少次」「某个道具掉率是否异常」。
2. 运营数据分析
玩家留存率（次日留存、7 日留存）
玩家在线时长分布
付费转化漏斗分析
不同区服、不同渠道的活跃数据对比

🔹 MySQL / Redis vs ClickHouse 的差异
MySQL / Redis
都是 OLTP（事务型/实时型）数据库，设计就是给前端服务高并发小请求的。
每次操作的数据量很小（读写一行/几个 key）。
高 QPS、小请求、低延迟 是设计目标。
所以 GameServer 直接连 MySQL / Redis 很常见。
ClickHouse
是 OLAP（分析型）数据库，优化目标完全不同：
擅长大批量写入（几千~几万行/批）
擅长大范围扫描查询
不擅长：小批次高频写入（例如每秒几万条单行 INSERT）。
如果 100 个 GameServer 都直接每次 INSERT 1 行，性能会急剧下降，甚至比 MySQL 还差。
👉 所以架构上不一样：
MySQL/Redis 适合实时业务数据。
ClickHouse 适合日志/埋点/分析数据，需要 批量写入 才能发挥威力。

所以100个GameServer 的用户数据收集 需要单独做一个收集服务器来集中存储用户的日志数据