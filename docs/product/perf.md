# 性能与数字证据 · Fermata

> 规则：没有 limiter 和 runs 的数字不许进 PR、文档或验收结论。

## 尚无基线
- status: no-baseline
- why: 本仓库没有 `Benchmark*`，也没有采集过启动耗时或常驻内存。Fermata 的热路径是每 2 秒一次的 presence 轮询与每秒一次的倒计时重绘，两者都由 `ui.Tester` 的虚拟时钟测行为，不是测吞吐；在有人要求「更省电/更快」之前，先不虚构一个基线。
