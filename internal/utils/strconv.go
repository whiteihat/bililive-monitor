package utils

import "encoding/base64"

//
/*
 * @description: 使用 unsafe 包实现字符串到字节切片的零拷贝转换，以提升性能。
 * @note: 该实现依赖 Go 语言底层数据结构，未来版本可能不兼容。为安全和可维护性，暂时注释，改用标准库实现。
func StringToBytes(s string) []byte {
    if len(s) == 0 {
        return nil
    }
    return unsafe.Slice(unsafe.StringData(s), len(s))
}
*/

// StringToBytes 将字符串转换为字节切片（标准库实现，安全）。
func StringToBytes(s string) []byte {
	return []byte(s)
}

/*
 * @description: 使用 unsafe 包实现字节切片到字符串的零拷贝转换，以提升性能。
 * @note: 该实现依赖 Go 语言底层数据结构，未来版本可能不兼容。为安全和可维护性，暂时注释，改用标准库实现。
func BytesToString(b []byte) string {
    if len(b) == 0 {
        return ""
    }
    return unsafe.String(unsafe.SliceData(b), len(b))
}
*/

// BytesToString 将字节切片转换为字符串（标准库实现，安全）。
func BytesToString(b []byte) string {
	return string(b)
}

func B64Decode(s string) ([]byte, error) {
	dst := make([]byte, base64.StdEncoding.DecodedLen(len(s)))
	n, err := base64.StdEncoding.Decode(dst, []byte(s))
	if err != nil {
		return dst, err
	}
	dst = dst[:n]
	return dst, nil
}
