//go:build ignore
// +build ignore

package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
)

func main() {
	// 设置环境变量
	env := []string{
		"GO111MODULE=on",
		"GOPROXY=https://goproxy.cn,direct",
		"GOSUMDB=sum.golang.google.cn",
		"CGO_ENABLED=0",
		"GOOS=linux",
		"GOARCH=amd64",
	}
	env = append(env, os.Environ()...)

	// 构建二进制文件
	fmt.Println("Building starter binary for Linux...")
	cmd := exec.Command("go", "build", "-o", "starter")
	cmd.Env = env
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil {
		fmt.Printf("Failed to build: %v\n", err)
		os.Exit(1)
	}

	// 复制 template 目录
	fmt.Println("Copying template directory...")
	if err := copyDir("../../template", "./template"); err != nil {
		fmt.Printf("Failed to copy template directory: %v\n", err)
		os.Exit(1)
	}

	// 删除旧镜像
	fmt.Println("Removing old Docker image...")
	cmd = exec.Command("docker", "rmi", "aaxing/go-server-template:latest")
	cmd.Run() // 忽略错误，因为镜像可能不存在

	// 构建 Docker 镜像
	fmt.Println("Building Docker image...")
	
	// 根据操作系统选择不同的 Docker 构建命令
	var dockerCmd *exec.Cmd
	if runtime.GOOS == "windows" {
		// Windows 上使用默认构建器
		dockerCmd = exec.Command("docker", "build", "-t", "aaxing/go-server-template", "-f", "Dockerfile.local", ".")
	} else {
		// macOS 和 Linux 上使用 buildx
		dockerCmd = exec.Command("docker", "buildx", "build", "--load", "-t", "aaxing/go-server-template", "-f", "Dockerfile.local", ".")
	}
	
	dockerCmd.Stdout = os.Stdout
	dockerCmd.Stderr = os.Stderr
	if err := dockerCmd.Run(); err != nil {
		fmt.Printf("Failed to build Docker image: %v\n", err)
		cleanup()
		os.Exit(1)
	}

	// 清理
	fmt.Println("Cleaning up...")
	cleanup()
	fmt.Println("Build completed successfully!")
}

func cleanup() {
	os.Remove("starter")
	if runtime.GOOS == "windows" {
		os.Remove("starter.exe")
	}
	os.RemoveAll("template")
}

func copyDir(src, dst string) error {
	// 创建目标目录
	if err := os.MkdirAll(dst, 0755); err != nil {
		return err
	}

	// 读取源目录
	entries, err := os.ReadDir(src)
	if err != nil {
		return err
	}

	for _, entry := range entries {
		srcPath := filepath.Join(src, entry.Name())
		dstPath := filepath.Join(dst, entry.Name())

		if entry.IsDir() {
			if err := copyDir(srcPath, dstPath); err != nil {
				return err
			}
		} else {
			if err := copyFile(srcPath, dstPath); err != nil {
				return err
			}
		}
	}

	return nil
}

func copyFile(src, dst string) error {
	data, err := os.ReadFile(src)
	if err != nil {
		return err
	}
	return os.WriteFile(dst, data, 0644)
}
