package utils

import (
	"fmt"
	"regexp"
	"strings"
)

func ValidateEmployeeNo(employeeNo string) bool {
	if len(employeeNo) < 3 || len(employeeNo) > 20 {
		return false
	}
	matched, _ := regexp.MatchString(`^EMP\d+$`, employeeNo)
	return matched
}

func ValidateAssetFullName(fullName string) bool {
	if len(fullName) < 1 || len(fullName) > 100 {
		return false
	}
	matched, _ := regexp.MatchString(`^[a-z][a-z0-9_]*$`, fullName)
	return matched
}

func ValidateWeekNo(weekNo string) bool {
	matched, _ := regexp.MatchString(`^\d{4}-W\d{2}$`, weekNo)
	return matched
}

func ValidateDomain(domain string) bool {
	validDomains := map[string]bool{
		"ods": true,
		"dwd": true,
		"dws": true,
		"dim": true,
		"ads": true,
	}
	return validDomains[domain]
}

func ValidateTier(tier int) bool {
	return tier >= 1 && tier <= 5
}

func ValidateLeaveType(leaveType string) bool {
	validTypes := map[string]bool{
		"annual":  true,
		"sick":    true,
		"personal": true,
		"other":   true,
	}
	return validTypes[leaveType]
}

func ValidateNotifyPreference(pref string) bool {
	validPrefs := map[string]bool{
		"email": true,
		"slack": true,
		"both":  true,
		"none":  true,
	}
	return validPrefs[pref]
}

func SanitizeString(s string) string {
	return strings.TrimSpace(s)
}

func FormatEmployeeName(employeeNo, employeeName string) string {
	if employeeName == "" {
		return employeeNo
	}
	return fmt.Sprintf("%s (%s)", employeeName, employeeNo)
}

func ParseAssetFullName(fullName string) (layer, name string) {
	parts := strings.SplitN(fullName, "_", 2)
	if len(parts) == 2 {
		return parts[0], parts[1]
	}
	return "", fullName
}
