package utils

import (
	"crypto/md5"
	"encoding/hex"
	"fmt"
	"math/rand"
	"time"
)

// MD5Hash MD5加密
func MD5Hash(data string) string {
	hash := md5.Sum([]byte(data))
	return hex.EncodeToString(hash[:])
}

// GenerateUUID 生成UUID
func GenerateUUID() string {
	return fmt.Sprintf("%d%06d", time.Now().UnixNano(), rand.Intn(1000000))
}

// GenerateAlertNo 生成告警编号
func GenerateAlertNo() string {
	return fmt.Sprintf("ALT-%s-%04d", time.Now().Format("20060102"), rand.Intn(10000))
}

// Pagination 计算分页
func Pagination(page, pageSize, total int) (offset, totalPages int) {
	if page < 1 {
		page = 1
	}
	if pageSize < 1 {
		pageSize = 20
	}
	if pageSize > 100 {
		pageSize = 100
	}

	offset = (page - 1) * pageSize
	totalPages = (total + pageSize - 1) / pageSize

	return offset, totalPages
}

// InSlice 判断元素是否在切片中
func InSlice[T comparable](item T, slice []T) bool {
	for _, s := range slice {
		if s == item {
			return true
		}
	}
	return false
}

// ContainsString 判断字符串是否在字符串数组中
func ContainsString(slice []string, item string) bool {
	for _, s := range slice {
		if s == item {
			return true
		}
	}
	return false
}

// Coalesce 返回第一个非零值
func Coalesce[T comparable](values ...T) T {
	var zero T
	for _, v := range values {
		if v != zero {
			return v
		}
	}
	return zero
}

// MaskPhone 手机号脱敏
func MaskPhone(phone string) string {
	if len(phone) == 11 {
		return phone[:3] + "****" + phone[7:]
	}
	return phone
}

// MaskEmail 邮箱脱敏
func MaskEmail(email string) string {
	atIndex := -1
	for i, c := range email {
		if c == '@' {
			atIndex = i
			break
		}
	}
	if atIndex > 3 {
		return email[:2] + "***" + email[atIndex-1:]
	}
	return email
}
