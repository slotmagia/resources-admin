// Package encrypt
// @Link  https://github.com/bufanyun/hotgo
// @Copyright  Copyright (c) 2023 HotGo CLI
// @Author  Ms <133814250@qq.com>
// @License  https://github.com/bufanyun/hotgo/blob/master/LICENSE
package encrypt

import (
	"crypto/md5"
	"crypto/rand"
	"encoding/binary"
	"fmt"
	"hash/fnv"
	"time"
)

// Md5ToString 生成md5
func Md5ToString(str string) string {
	return fmt.Sprintf("%x", md5.Sum([]byte(str)))
}

// Md5 生成md5
func Md5(b []byte) string {
	return fmt.Sprintf("%x", md5.Sum(b))
}

func Hash32(b []byte) uint32 {
	h := fnv.New32a()
	h.Write(b)
	return h.Sum32()
}

// GenerateSalt 生成随机盐值
func GenerateSalt() string {
	// 使用当前时间戳 + 随机数生成盐值
	return Md5ToString(fmt.Sprintf("%d_%d", time.Now().UnixNano(), generateRandomNumber()))
}

// HashPassword 对密码进行哈希加密
func HashPassword(password, salt string) string {
	return Md5ToString(password + salt)
}

// VerifyPassword 验证密码
func VerifyPassword(password, hashedPassword string) bool {
	// 简单的MD5验证，实际项目中应该使用更安全的方式
	fmt.Println("===========", Md5ToString(password))
	fmt.Println("===========", hashedPassword)
	return Md5ToString(password) == hashedPassword
}

// generateRandomNumber 生成随机数
func generateRandomNumber() int64 {
	buf := make([]byte, 8)
	rand.Read(buf)
	return int64(binary.LittleEndian.Uint64(buf))
}
