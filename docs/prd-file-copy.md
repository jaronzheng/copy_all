# 示例：文件复制工具

## 功能需求：文件复制工具

### 背景
用户需要一个简单的文件复制工具，支持单个文件和目录复制。

### 用户场景
1. 用户类型：普通用户
2. 使用场景：备份文件、迁移数据
3. 预期结果：快速、准确复制文件

### 功能描述

#### 核心功能
1. **单文件复制**: 复制单个文件到目标路径
2. **目录复制**: 递归复制整个目录
3. **进度显示**: 显示复制进度
4. **错误处理**: 处理权限、空间不足等错误

#### 命令格式
```bash
# 单文件复制
copy_all source.txt dest.txt

# 目录复制
copy_all -r source_dir/ dest_dir/

# 显示进度
copy_all -progress large_file.iso /backup/
```

### 技术方案

#### 语言选择
- Go（高性能、跨平台）

#### 核心模块
```
src/
├── copy.go        # 复制核心逻辑
├── file.go        # 文件操作
├── dir.go         # 目录操作
├── progress.go    # 进度显示
└── main.go        # 入口
```

#### 数据结构
```go
type CopyOptions struct {
    Source      string
    Destination string
    Recursive   bool
    ShowProgress bool
    BufferSize  int
}

type CopyResult struct {
    TotalBytes   int64
    CopiedBytes  int64
    FilesCount   int
    DirsCount    int
    Errors       []error
}
```

### 验收标准
- [ ] 单文件复制功能正常
- [ ] 目录递归复制功能正常
- [ ] 进度显示准确
- [ ] 错误处理完善
- [ ] 单元测试覆盖率 > 80%
- [ ] 支持 Windows/Linux/macOS

### 工作量评估
- 预估时间：2天
- 优先级：P0

---

## 任务拆分

### Issue #1: 实现单文件复制
- **类型**: feature
- **优先级**: P0
- **预估**: 4小时
- **分配**: dev

### Issue #2: 实现目录递归复制
- **类型**: feature
- **优先级**: P1
- **预估**: 4小时
- **分配**: dev

### Issue #3: 实现进度显示
- **类型**: feature
- **优先级**: P1
- **预估**: 2小时
- **分配**: dev

### Issue #4: 编写单元测试
- **类型**: test
- **优先级**: P0
- **预估**: 4小时
- **分配**: test

---

*此文档由产品 Agent 创建*