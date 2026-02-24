package main

import (
	"fmt"
	"strings"
)

// ตัวแปรสำหรับเก็บคำอ่านภาษาไทย
var thaiNumbers = []string{"ศูนย์", "หนึ่ง", "สอง", "สาม", "สี่", "ห้า", "หก", "เจ็ด", "แปด", "เก้า"}
var thaiUnits = []string{"แสน", "หมื่น", "พัน", "ร้อย", "สิบ", ""} // จากหลักสูงไปต่ำ
var thaiMillions = []string{"", "ล้าน", "ล้านล้าน"}

// readSixDigits อ่านตัวเลขไม่เกิน 6 หลัก (0-999,999)
func readSixDigits(num int) string {
	if num == 0 {
		return ""
	}

	var result strings.Builder
	// แปลงเลขเป็น array ของตัวเลข (จากหลักแสนถึงหลักหน่วย)
	digits := make([]int, 6)
	for i := 5; i >= 0; i-- {
		digits[i] = num % 10
		num /= 10
	}

	// อ่านจากหลักที่สูงสุดไปต่ำสุด
	for i := 0; i < 6; i++ {
		if digits[i] == 0 {
			continue
		}

		// จัดการกรณีพิเศษสำหรับหลักสิบ
		if i == 4 { // หลักสิบ
			if digits[i] == 1 {
				result.WriteString("สิบ")
				continue
			} else if digits[i] == 2 {
				result.WriteString("ยี่สิบ")
				continue
			}
		}

		// จัดการกรณีพิเศษสำหรับหลักหน่วย
		if i == 5 { // หลักหน่วย
			// ตรวจสอบว่ามีเลขในหลักสูงกว่าหรือไม่
			hasHigherDigits := false
			for j := 0; j < 5; j++ {
				if digits[j] != 0 {
					hasHigherDigits = true
					break
				}
			}
			if digits[i] == 1 && hasHigherDigits {
				result.WriteString("เอ็ด")
				continue
			} else {
				result.WriteString(thaiNumbers[digits[i]])
				continue
			}
		}

		// กรณีทั่วไป
		result.WriteString(thaiNumbers[digits[i]])
		result.WriteString(thaiUnits[i])
	}

	return result.String()
}

// Convert แปลงตัวเลขเป็นคำอ่านภาษาไทย
func Convert(num int64) string {
	if num == 0 {
		return "ศูนย์"
	}

	// คำนวณจำนวนกลุ่มที่ต้องการ
	tempNum := num
	groupCount := 0
	for tempNum > 0 {
		tempNum /= 1000000
		groupCount++
	}

	var groups []string
	tempNum = num

	// แบ่งเป็นกลุ่มละ 6 หลักจากขวาไปซ้าย
	for tempNum > 0 {
		group := tempNum % 1000000
		if group > 0 {
			groupText := readSixDigits(int(group))
			if groupText != "" {
				groups = append([]string{groupText}, groups...)
			}
		} else {
			// ถ้า group เป็น 0 แต่ยังไม่ใช่กลุ่มสุดท้าย ให้เพิ่ม placeholder
			if len(groups) < groupCount {
				groups = append([]string{"ZERO"}, groups...)
			}
		}
		tempNum /= 1000000
	}

	// สร้างผลลัพธ์สุดท้าย
	var result strings.Builder
	for i, group := range groups {
		if i > 0 {
			result.WriteString("ล้าน")
		}
		if group != "ZERO" {
			// ถ้าเป็นกลุ่มสุดท้ายและเป็น "หนึ่ง" และมีกลุ่มก่อนหน้า ให้เปลี่ยนเป็น "เอ็ด"
			if i == len(groups)-1 && i > 0 && group == "หนึ่ง" {
				result.WriteString("เอ็ด")
			} else {
				result.WriteString(group)
			}
		}
	}

	return result.String()
}

func main() {
	// ทดสอบฟังก์ชัน
	testCases := []int64{
		0,
		1,
		5,
		10,
		11,
		21,
		101,
		1001,
		101001,
		1000001,
		1234567890123,
		15621,
		100000000000000, // ล้านล้าน
		200000000000001, // สองแสนล้านล้านเอ็ด
	}

	fmt.Println("=== Thai Number Reader ===")
	for _, num := range testCases {
		fmt.Printf("%d -> %s\n", num, Convert(num))
	}

	// Debug กรณีพิเศษ
	fmt.Println("\n=== Debug ===")
	debugNum := int64(100000000000000)
	fmt.Printf("Debug: %d\n", debugNum)

	// แยกตัวเลขออกเป็นกลุ่ม
	var groups []string
	tempNum := debugNum
	for tempNum > 0 {
		group := tempNum % 1000000
		if group > 0 {
			groupText := readSixDigits(int(group))
			fmt.Printf("Group: %d -> %s\n", group, groupText)
			groups = append([]string{groupText}, groups...)
		}
		tempNum /= 1000000
	}
	fmt.Printf("Groups: %v\n", groups)
}
