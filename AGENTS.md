# AGENTS.md

本仓库为多项目 Monorepo，各子项目位于 `src/` 下；进入具体子项目时，优先遵循该目录下的 `AGENTS.md` 或 `AGENTS.example.md`。

## 交互与计划规范

- 所有回复、实施计划（`implementation_plan.md`）与总结（`walkthrough.md`）一律使用中文。
- 只要用户消息包含 `/plan`，**无论任务多小（包括 `git commit`、修改单行配置等）**，都必须先输出中文计划并等待用户明确批准；严禁自行假设“用户忘了删 `/plan`”或跳过计划提前执行任何写文件、改配置或修改状态的命令。

## 代码规范

- 代码可读性优先，不为了写测试而拆分清晰流程或引入多余抽象。
- 文件内按调用关系**自顶向下**排列：主要入口类型/函数在前，下层实现与辅助函数紧随其后。

## 测试与构建

- 测试数量与风险匹配，覆盖关键边界与回归风险即可，避免低收益重复测试。
- 改动 `src/c1c2`、`src/utils` 等公共包时，同时验证依赖模块能够正常构建。

## Git 规范

- 不要自动暂存改动；仅在明确要求时运行 `git add` 与 `git commit`。
- 提交前先看近期 `git log`，沿用 `<子项目>/<type>: <english short description>`（根目录改动用 `docs:`、`chore:` 等），并附带模型与推理强度：

```text
<prefix>: <short description>

Model: <模型小写 slug，如 gpt-6.1-terra>
Reasoning-Effort: <推理强度原样大小写，如 Medium>
```

无法确认实际模型或推理强度时，先询问用户。
