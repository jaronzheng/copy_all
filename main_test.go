package main

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

func TestCopyFile(t *testing.T) {
	// 创建临时目录
	tempDir, err := os.MkdirTemp("", "copy_all_test")
	if err != nil {
		t.Fatalf("创建临时目录失败：%v", err)
	}
	defer os.RemoveAll(tempDir)

	// 创建源文件
	sourceFile := filepath.Join(tempDir, "source.txt")
	content := []byte("测试内容 - 文件复制工具测试")
	if err := os.WriteFile(sourceFile, content, 0644); err != nil {
		t.Fatalf("创建源文件失败：%v", err)
	}

	// 测试复制
	stats := &CopyStats{}
	destFile := filepath.Join(tempDir, "dest.txt")

	if _, err := copyFile(sourceFile, destFile, stats); err != nil {
		t.Errorf("复制文件失败：%v", err)
	}

	// 验证目标文件存在
	if _, err := os.Stat(destFile); os.IsNotExist(err) {
		t.Error("目标文件不存在")
	}

	// 验证内容一致
	destContent, err := os.ReadFile(destFile)
	if err != nil {
		t.Errorf("读取目标文件失败：%v", err)
	}

	if string(destContent) != string(content) {
		t.Errorf("内容不一致：期望 %s, 实际 %s", content, destContent)
	}

	// 验证统计
	if stats.CopiedFiles != 1 {
		t.Errorf("复制的文件数不对：期望 1, 实际 %d", stats.CopiedFiles)
	}
}

func TestCopyFileNonExistent(t *testing.T) {
	stats := &CopyStats{}
	_, err := copyFile("/nonexistent/file.txt", "/tmp/dest.txt", stats)
	if err == nil {
		t.Error("期望错误，但没有返回错误")
	}
}

func TestCopyDir(t *testing.T) {
	// 创建临时目录
	tempDir, err := os.MkdirTemp("", "copy_all_dir_test")
	if err != nil {
		t.Fatalf("创建临时目录失败：%v", err)
	}
	defer os.RemoveAll(tempDir)

	// 创建源目录结构
	srcDir := filepath.Join(tempDir, "src")
	if err := os.MkdirAll(filepath.Join(srcDir, "subdir"), 0755); err != nil {
		t.Fatalf("创建源目录失败：%v", err)
	}

	// 创建测试文件
	files := map[string]string{
		"file1.txt":        "文件 1 内容",
		"file2.txt":        "文件 2 内容",
		"subdir/file3.txt": "子目录文件内容",
	}

	for path, content := range files {
		fullPath := filepath.Join(srcDir, path)
		if err := os.WriteFile(fullPath, []byte(content), 0644); err != nil {
			t.Fatalf("创建文件失败 %s: %v", path, err)
		}
	}

	// 测试目录复制
	opts := &CopyOptions{
		Source:      srcDir,
		Destination: filepath.Join(tempDir, "dst"),
		Recursive:   true,
		Workers:     2,
	}

	stats := &CopyStats{}
	if err := copyDir(opts, stats); err != nil {
		t.Errorf("复制目录失败：%v", err)
	}

	// 验证统计
	if stats.TotalFiles != 3 {
		t.Errorf("总文件数不对：期望 3, 实际 %d", stats.TotalFiles)
	}
	if stats.CopiedFiles != 3 {
		t.Errorf("复制的文件数不对：期望 3, 实际 %d", stats.CopiedFiles)
	}

	// 验证文件存在
	for path, content := range files {
		dstPath := filepath.Join(opts.Destination, path)
		data, err := os.ReadFile(dstPath)
		if err != nil {
			t.Errorf("目标文件不存在：%s", dstPath)
			continue
		}
		if string(data) != content {
			t.Errorf("文件内容不一致：%s", path)
		}
	}
}

func TestFormatBytes(t *testing.T) {
	tests := []struct {
		bytes    int64
		expected string
	}{
		{0, "0 B"},
		{100, "100 B"},
		{1024, "1.0 KB"},
		{1536, "1.5 KB"},
		{1048576, "1.0 MB"},
		{1073741824, "1.0 GB"},
	}

	for _, tt := range tests {
		result := formatBytes(tt.bytes)
		if result != tt.expected {
			t.Errorf("formatBytes(%d) = %s, 期望 %s", tt.bytes, result, tt.expected)
		}
	}
}

func TestCopyStatsAddError(t *testing.T) {
	stats := &CopyStats{}

	stats.addError(fmt.Errorf("错误 1"))
	stats.addError(fmt.Errorf("错误 2"))

	if len(stats.Errors) != 2 {
		t.Errorf("错误数不对：期望 2, 实际 %d", len(stats.Errors))
	}
}

func TestCalculateSHA256(t *testing.T) {
	// 创建临时文件
	tempDir, err := os.MkdirTemp("", "sha256_test")
	if err != nil {
		t.Fatalf("创建临时目录失败：%v", err)
	}
	defer os.RemoveAll(tempDir)

	// 创建测试文件
	testFile := filepath.Join(tempDir, "test.txt")
	content := []byte("hello world")
	if err := os.WriteFile(testFile, content, 0644); err != nil {
		t.Fatalf("创建测试文件失败：%v", err)
	}

	// 计算 SHA256
	hash, err := calculateSHA256(testFile)
	if err != nil {
		t.Fatalf("计算 SHA256 失败：%v", err)
	}

	// 验证：echo -n "hello world" | sha256sum = b94d27b9934d3e08a52e52d7da7dabfac484efe37a5380ee9088f7ace2efcde9
	expected := "b94d27b9934d3e08a52e52d7da7dabfac484efe37a5380ee9088f7ace2efcde9"
	if hash != expected {
		t.Errorf("SHA256 不匹配：期望 %s, 实际 %s", expected, hash)
	}
}

func TestCalculateSHA256_NonExistent(t *testing.T) {
	_, err := calculateSHA256("/nonexistent/file.txt")
	if err == nil {
		t.Error("期望错误，但没有返回错误")
	}
}

func TestCopyFileWithSHA256(t *testing.T) {
	tempDir, err := os.MkdirTemp("", "sha256_copy_test")
	if err != nil {
		t.Fatalf("创建临时目录失败：%v", err)
	}
	defer os.RemoveAll(tempDir)

	// 创建源文件
	sourceFile := filepath.Join(tempDir, "source.txt")
	content := []byte("测试 SHA256 校验")
	if err := os.WriteFile(sourceFile, content, 0644); err != nil {
		t.Fatalf("创建源文件失败：%v", err)
	}

	// 计算源文件 SHA256
	srcHash, err := calculateSHA256(sourceFile)
	if err != nil {
		t.Fatalf("计算源文件 SHA256 失败：%v", err)
	}

	// 复制文件
	stats := &CopyStats{}
	destFile := filepath.Join(tempDir, "dest.txt")
	_, err = copyFile(sourceFile, destFile, stats)
	if err != nil {
		t.Errorf("复制文件失败：%v", err)
	}

	// 验证目标文件 SHA256
	dstHash, err := calculateSHA256(destFile)
	if err != nil {
		t.Fatalf("计算目标文件 SHA256 失败：%v", err)
	}

	if srcHash != dstHash {
		t.Errorf("SHA256 不匹配：源=%s, 目标=%s", srcHash, dstHash)
	}
}

func TestCopyFileWithVerification(t *testing.T) {
	tempDir, err := os.MkdirTemp("", "verify_test")
	if err != nil {
		t.Fatalf("创建临时目录失败：%v", err)
	}
	defer os.RemoveAll(tempDir)

	// 创建源文件
	sourceFile := filepath.Join(tempDir, "source.txt")
	content := []byte("验证测试内容")
	if err := os.WriteFile(sourceFile, content, 0644); err != nil {
		t.Fatalf("创建源文件失败：%v", err)
	}

	// 复制并验证
	stats := &CopyStats{}
	destFile := filepath.Join(tempDir, "dest.txt")

	_, err = copyFile(sourceFile, destFile, stats)
	if err != nil {
		t.Fatalf("复制失败：%v", err)
	}

	// 验证 SHA256 一致
	srcHash, _ := calculateSHA256(sourceFile)
	dstHash, _ := calculateSHA256(destFile)
	if srcHash != dstHash {
		t.Error("源文件和目标文件 SHA256 不一致")
	}
}

// 基准测试
func BenchmarkCopyFile(b *testing.B) {
	// 创建临时文件
	tempDir, err := os.MkdirTemp("", "bench")
	if err != nil {
		b.Fatalf("创建临时目录失败：%v", err)
	}
	defer os.RemoveAll(tempDir)

	// 创建 1MB 测试文件
	sourceFile := filepath.Join(tempDir, "source.dat")
	data := make([]byte, 1024*1024)
	os.WriteFile(sourceFile, data, 0644)

	destFile := filepath.Join(tempDir, "dest.dat")

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		stats := &CopyStats{}
		copyFile(sourceFile, destFile, stats)
	}
}

func BenchmarkCalculateSHA256(b *testing.B) {
	tempDir, err := os.MkdirTemp("", "bench")
	if err != nil {
		b.Fatalf("创建临时目录失败：%v", err)
	}
	defer os.RemoveAll(tempDir)

	// 创建 1MB 测试文件
	testFile := filepath.Join(tempDir, "test.dat")
	data := make([]byte, 1024*1024)
	os.WriteFile(testFile, data, 0644)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		calculateSHA256(testFile)
	}
}
