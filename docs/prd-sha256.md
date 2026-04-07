# SHA256 文件校验功能

## 背景

在文件复制场景中，用户需要确保复制后的文件与源文件完全一致，尤其是备份重要数据、迁移关键文件时。SHA256 校验和可以提供密码学级别的文件完整性保证。

## 用户场景

1. **备份验证**: 用户备份重要文件后，需要确认备份文件与源文件完全一致
2. **传输完整性**: 大文件复制过程中可能发生静默错误，需要校验确认
3. **安全审计**: 生成校验和文件用于后续定期验证文件是否被篡改
4. **批量校验**: 目录复制后需要验证所有文件的完整性

## 功能描述

### 核心功能

| 功能 | 说明 | 命令行参数 |
|------|------|-----------|
| 复制时生成 SHA256 | 复制文件时自动计算并生成 `.sha256` 校验和文件 | `--sha256` |
| 复制后自动验证 | 复制完成后立即验证目标文件与源文件 SHA256 是否一致 | `-v`, `--verify` |
| 标准格式输出 | 校验和文件使用 BSD/GNU 兼容格式 | - |

### 命令格式

```bash
# 复制并生成校验和文件
copy_all --sha256 file.txt backup.txt
# 生成：backup.txt.sha256 (内容：abc123...  file.txt)

# 复制并验证 SHA256
copy_all -v source.txt dest.txt
# 输出：✓ SHA256 验证通过：abc123...

# 递归复制目录并生成所有文件的校验和
copy_all -r --sha256 src/ backup/

# 组合使用：复制 + 验证 + 生成校验和
copy_all -v --sha256 large.iso /backup/large.iso
```

### 校验和文件格式

`.sha256` 文件采用标准格式（与 `sha256sum` 命令兼容）：
```
<64 位十六进制哈希>  <文件名>
```

示例：
```
b94d27b9934d3e08a52e52d7da7dabfac484efe37a5380ee9088f7ace2efcde9  file.txt
```

## 技术方案

### 实现架构

```
main.go
├── CopyOptions
│   ├── VerifySHA256   bool  // 验证选项
│   └── GenerateSHA256 bool  // 生成选项
├── calculateSHA256(filePath string) (string, error)
├── copyFile(src, dst string) (string, error)  // 返回源文件 SHA256
└── runCopy(opts *CopyOptions) error
```

### 核心算法

1. **计算 SHA256**:
   - 使用 `crypto/sha256` 标准库
   - 32KB 分块读取，支持大文件
   - 返回 64 位十六进制字符串

2. **验证流程**:
   ```
   打开源文件 → 计算 SHA256 → 复制文件 → 打开目标文件 → 计算 SHA256 → 比较
   ```

3. **生成校验和文件**:
   ```
   复制完成 → 写入 .sha256 文件 → 标准格式输出
   ```

### 依赖

- Go 标准库：`crypto/sha256`, `encoding/hex`, `io`
- 无外部依赖

## 验收标准

- [ ] `-v/--verify` 参数正确验证复制文件完整性
- [ ] `--sha256` 参数正确生成 `.sha256` 校验和文件
- [ ] 校验和文件格式与 `sha256sum` 命令兼容
- [ ] SHA256 计算使用 32KB buffer 支持大文件
- [ ] 验证失败时返回明确错误信息
- [ ] 单元测试覆盖 `calculateSHA256` 函数
- [ ] 测试用例验证 "hello world" 的 SHA256 值

## 工作量评估

- 预估时间：1 天
- 优先级：P0
- 状态：**已完成** (代码已实现)

---

## 任务拆分

### Issue #5: SHA256 文件校验功能

- **类型**: feature
- **优先级**: P0
- **状态**: 已完成
- **实现文件**: `main.go`

**功能点**:
1. `calculateSHA256` 函数实现（第 302-326 行）
2. `CopyOptions.VerifySHA256` 和 `GenerateSHA256` 选项（第 22-23 行）
3. `-v/--verify` 命令行参数支持（第 78-79 行）
4. `--sha256` 命令行参数支持（第 80-81 行）
5. 复制后验证逻辑（第 156-166 行）
6. 生成校验和文件逻辑（第 168-176 行）

**验收结果**:
- 代码已实现所有功能
- 实现计划文档：`docs/superpowers/plans/2026-04-07-sha256-checksum.md`

---

*此文档由产品 Agent 创建*
