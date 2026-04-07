# File Copy Tool Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** 实现完整的文件复制工具，支持目录递归复制、进度显示和并发复制

**Architecture:** 
- `copyFile` 使用 io.Copy 流式复制大文件，支持进度回调
- `copyDir` 使用 filepath.WalkDir 遍历目录，goroutine 并发复制文件
- 进度通过 shared ProgressCounter 结构体跟踪，使用 atomic 保证并发安全

**Tech Stack:** Go standard library (io, os, filepath, sync/atomic, goroutines)

---

### Task 1: 实现 copyFile 带进度支持

**Files:**
- Modify: `src/main.go:71-91`

- [ ] **Step 1: 添加 ProgressCounter 结构体和修改 copyFile 函数**

修改 `src/main.go`，在 `CopyOptions` 后添加：

```go
// ProgressCounter 进度计数器
type ProgressCounter struct {
	FilesCopied int64
	BytesCopied int64
}
```

修改 `copyFile` 函数签名和实现：

```go
// copyFile 复制单个文件
func copyFile(opts *CopyOptions, counter *ProgressCounter) error {
	// 打开源文件
	srcFile, err := os.Open(opts.Source)
	if err != nil {
		return fmt.Errorf("打开源文件失败：%w", err)
	}
	defer srcFile.Close()

	// 获取文件大小
	info, err := srcFile.Stat()
	if err != nil {
		return fmt.Errorf("获取文件信息失败：%w", err)
	}
	fileSize := info.Size()

	// 创建目标文件
	dstFile, err := os.Create(opts.Destination)
	if err != nil {
		return fmt.Errorf("创建目标文件失败：%w", err)
	}
	defer dstFile.Close()

	// 使用 io.CopyBuffer 进行流式复制
	buf := make([]byte, 32*1024) // 32KB buffer
	written, err := io.CopyBuffer(dstFile, srcFile, buf)
	if err != nil {
		return fmt.Errorf("复制文件内容失败：%w", err)
	}

	// 更新进度
	if counter != nil {
		atomic.AddInt64(&counter.FilesCopied, 1)
		atomic.AddInt64(&counter.BytesCopied, written)
		if opts.ShowProgress {
			fmt.Printf("\r已复制：%d 文件，%s", counter.FilesCopied, formatBytes(counter.BytesCopied))
		}
	}

	return nil
}
```

同时添加 `formatBytes` 辅助函数：

```go
// formatBytes 格式化字节数
func formatBytes(bytes int64) string {
	const unit = 1024
	if bytes < unit {
		return fmt.Sprintf("%d B", bytes)
	}
	div, exp := int64(unit), 0
	for n := bytes / unit; n >= unit; n /= unit {
		div *= unit
		exp++
	}
	return fmt.Sprintf("%.2f %cB", float64(bytes)/float64(div), "KMGTPE"[exp])
}
```

并在 import 中添加 `"io"` 和 `"sync/atomic"`

- [ ] **Step 2: 更新 runCopy 调用 copyFile 时传入 counter**

修改 `runCopy` 函数，在函数开始处创建 counter：

```go
func runCopy(opts *CopyOptions) error {
	counter := &ProgressCounter{}
	
	// 检查源路径
	info, err := os.Stat(opts.Source)
	if err != nil {
		return fmt.Errorf("源路径不存在：%w", err)
	}

	if info.IsDir() {
		if !opts.Recursive {
			return fmt.Errorf("源是目录，请使用 -r 选项")
		}
		return copyDir(opts, counter)
	}

	return copyFile(opts, counter)
}
```

- [ ] **Step 3: 运行测试验证**

```bash
cd D:\auto_code\copy_all && go test ./tests/... -v -run TestCopyFile
```

### Task 2: 实现 copyDir 递归复制目录

**Files:**
- Modify: `src/main.go:93-101`

- [ ] **Step 1: 实现 copyDir 函数**

```go
// copyDir 复制目录
func copyDir(opts *CopyOptions, counter *ProgressCounter) error {
	// 创建目标目录
	if err := os.MkdirAll(opts.Destination, 0755); err != nil {
		return fmt.Errorf("创建目标目录失败：%w", err)
	}

	// 遍历源目录
	err := filepath.WalkDir(opts.Source, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}

		// 计算相对路径
		relPath, err := filepath.Rel(opts.Source, path)
		if err != nil {
			return err
		}
		
		// 跳过根目录
		if relPath == "." {
			return nil
		}

		dstPath := filepath.Join(opts.Destination, relPath)

		if d.IsDir() {
			// 创建子目录
			if err := os.MkdirAll(dstPath, 0755); err != nil {
				return err
			}
			return nil
		}

		// 复制文件
		fileOpts := &CopyOptions{
			Source:       path,
			Destination:  dstPath,
			ShowProgress: opts.ShowProgress,
		}
		return copyFile(fileOpts, counter)
	})

	return err
}
```

- [ ] **Step 2: 添加目录复制测试**

在 `tests/main_test.go` 添加：

```go
func TestCopyDir(t *testing.T) {
	// 创建临时目录
	tempDir, err := os.MkdirTemp("", "copy_all_test")
	if err != nil {
		t.Fatalf("创建临时目录失败：%v", err)
	}
	defer os.RemoveAll(tempDir)

	// 创建子目录和文件
	subDir := filepath.Join(tempDir, "subdir")
	os.MkdirAll(subDir, 0755)
	
	sourceFile := filepath.Join(subDir, "test.txt")
	content := []byte("测试内容")
	os.WriteFile(sourceFile, content, 0644)

	// 测试复制目录
	destDir := filepath.Join(tempDir, "dest")
	opts := &CopyOptions{
		Source:      tempDir,
		Destination: destDir,
		Recursive:   true,
	}

	if err := runCopy(opts); err != nil {
		t.Fatalf("复制目录失败：%v", err)
	}

	// 验证目录结构
	destFile := filepath.Join(destDir, "subdir", "test.txt")
	if _, err := os.Stat(destFile); os.IsNotExist(err) {
		t.Error("复制后的文件不存在")
	}
	
	destContent, err := os.ReadFile(destFile)
	if err != nil {
		t.Fatalf("读取目标文件失败：%v", err)
	}
	if string(destContent) != string(content) {
		t.Errorf("内容不一致")
	}
}
```

- [ ] **Step 3: 运行测试验证**

```bash
cd D:\auto_code\copy_all && go test ./tests/... -v
```

### Task 3: 实现并发复制

**Files:**
- Modify: `src/main.go:93-130` (copyDir 函数)

- [ ] **Step 1: 添加 worker pool 实现并发复制**

修改 `copyDir` 使用 goroutine 并发复制：

```go
// copyDir 复制目录（并发版本）
func copyDir(opts *CopyOptions, counter *ProgressCounter) error {
	// 创建目标目录
	if err := os.MkdirAll(opts.Destination, 0755); err != nil {
		return fmt.Errorf("创建目标目录失败：%w", err)
	}

	// 收集所有文件
	type fileTask struct {
		src string
		dst string
	}
	var tasks []fileTask

	err := filepath.WalkDir(opts.Source, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}

		relPath, err := filepath.Rel(opts.Source, path)
		if err != nil {
			return err
		}
		
		if relPath == "." {
			return nil
		}

		dstPath := filepath.Join(opts.Destination, relPath)

		if d.IsDir() {
			if err := os.MkdirAll(dstPath, 0755); err != nil {
				return err
			}
		} else {
			tasks = append(tasks, fileTask{src: path, dst: dstPath})
		}
		return nil
	})
	if err != nil {
		return err
	}

	// 使用 worker pool 并发复制
	numWorkers := 4
	if len(tasks) < numWorkers {
		numWorkers = len(tasks)
	}
	if numWorkers == 0 {
		return nil
	}

	taskChan := make(chan fileTask, len(tasks))
	errChan := make(chan error, numWorkers)
	var wg sync.WaitGroup

	// 启动 worker
	for i := 0; i < numWorkers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for task := range taskChan {
				fileOpts := &CopyOptions{
					Source:       task.src,
					Destination:  task.dst,
					ShowProgress: opts.ShowProgress,
				}
				if err := copyFile(fileOpts, counter); err != nil {
					errChan <- err
					return
				}
			}
		}()
	}

	// 发送任务
	for _, task := range tasks {
		taskChan <- task
	}
	close(taskChan)

	// 等待完成
	go func() {
		wg.Wait()
		close(errChan)
	}()

	// 检查错误
	if err := <-errChan; err != nil {
		return err
	}

	return nil
}
```

- [ ] **Step 2: 添加 sync 包 import**

在 import 中添加 `"sync"`

- [ ] **Step 3: 运行测试验证**

```bash
cd D:\auto_code\copy_all && go test ./tests/... -v
```

### Task 4: 完善错误处理和命令行输出

**Files:**
- Modify: `src/main.go:17-46` (main 和 runCopy)

- [ ] **Step 1: 完善 main 函数输出**

修改 main 函数，在复制完成后输出统计：

```go
func main() {
	// 解析命令行参数
	recursive := flag.Bool("r", false, "递归复制目录")
	progress := flag.Bool("progress", false, "显示复制进度")
	flag.Parse()

	args := flag.Args()
	if len(args) < 2 {
		fmt.Println("用法：copy_all [选项] <源路径> <目标路径>")
		fmt.Println("选项:")
		fmt.Println("  -r        递归复制目录")
		fmt.Println("  -progress 显示复制进度")
		os.Exit(1)
	}

	opts := &CopyOptions{
		Source:       args[0],
		Destination:  args[1],
		Recursive:    *recursive,
		ShowProgress: *progress,
	}

	// 执行复制
	counter := &ProgressCounter{}
	if err := runCopyWithCounter(opts, counter); err != nil {
		fmt.Fprintf(os.Stderr, "错误：%v\n", err)
		os.Exit(1)
	}

	if opts.ShowProgress {
		fmt.Println()
	}
	fmt.Printf("复制完成！已复制 %d 个文件，总计 %s\n", 
		counter.FilesCopied, formatBytes(counter.BytesCopied))
}
```

- [ ] **Step 2: 添加 runCopyWithCounter 函数**

```go
// runCopyWithCounter 执行复制操作（带进度计数）
func runCopyWithCounter(opts *CopyOptions, counter *ProgressCounter) error {
	// 检查源路径
	info, err := os.Stat(opts.Source)
	if err != nil {
		return fmt.Errorf("源路径不存在：%w", err)
	}

	if info.IsDir() {
		if !opts.Recursive {
			return fmt.Errorf("源是目录，请使用 -r 选项")
		}
		return copyDir(opts, counter)
	}

	return copyFile(opts, counter)
}
```

- [ ] **Step 3: 移除旧的 runCopy 或标记为废弃**

保留 `runCopy` 用于向后兼容测试，内部调用新函数：

```go
// runCopy 执行复制操作（向后兼容）
func runCopy(opts *CopyOptions) error {
	return runCopyWithCounter(opts, &ProgressCounter{})
}
```

- [ ] **Step 4: 运行所有测试验证**

```bash
cd D:\auto_code\copy_all && go test ./tests/... -v
```

### Task 5: 手动测试和验证

**Files:**
- 无代码修改

- [ ] **Step 1: 构建程序**

```bash
cd D:\auto_code\copy_all && go build -o copy_all.exe ./src
```

- [ ] **Step 2: 测试单文件复制**

```bash
echo "test content" > test_source.txt
./copy_all.exe test_source.txt test_dest.txt
cat test_dest.txt
rm test_source.txt test_dest.txt
```

- [ ] **Step 3: 测试目录复制**

```bash
mkdir -p test_dir/subdir
echo "file1" > test_dir/file1.txt
echo "file2" > test_dir/subdir/file2.txt
./copy_all.exe -r -progress test_dir test_dir_copy
rm -rf test_dir test_dir_copy
```
