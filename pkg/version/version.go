package version

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

// CompareVersions сравнивает версии согласно оператору
// Операторы: >=, <=, ==, >, <
func CompareVersions(version, constraint string) (bool, error) {
	// Удаляем пробелы
	constraint = strings.TrimSpace(constraint)

	if constraint == "" {
		return true, nil
	}

	// Парсим оператор
	var op string
	var requiredVersion string

	if strings.HasPrefix(constraint, ">=") {
		op = ">="
		requiredVersion = strings.TrimSpace(constraint[2:])
	} else if strings.HasPrefix(constraint, "<=") {
		op = "<="
		requiredVersion = strings.TrimSpace(constraint[2:])
	} else if strings.HasPrefix(constraint, ">") {
		op = ">"
		requiredVersion = strings.TrimSpace(constraint[1:])
	} else if strings.HasPrefix(constraint, "<") {
		op = "<"
		requiredVersion = strings.TrimSpace(constraint[1:])
	} else if strings.HasPrefix(constraint, "==") {
		op = "=="
		requiredVersion = strings.TrimSpace(constraint[2:])
	} else {
		// По умолчанию ==
		op = "=="
		requiredVersion = constraint
	}

	comparison, err := CompareVersionStrings(version, requiredVersion)
	if err != nil {
		return false, err
	}

	switch op {
	case ">=":
		return comparison >= 0, nil
	case "<=":
		return comparison <= 0, nil
	case ">":
		return comparison > 0, nil
	case "<":
		return comparison < 0, nil
	case "==":
		return comparison == 0, nil
	default:
		return false, fmt.Errorf("unknown operator: %s", op)
	}
}

// CompareVersionStrings сравнивает две версии в формате семантического версионирования
// Возвращает: -1 если v1 < v2, 0 если v1 == v2, 1 если v1 > v2
func CompareVersionStrings(v1, v2 string) (int, error) {
	parts1 := parseVersion(v1)
	parts2 := parseVersion(v2)

	maxLen := len(parts1)
	if len(parts2) > maxLen {
		maxLen = len(parts2)
	}

	for i := 0; i < maxLen; i++ {
		var p1, p2 int
		if i < len(parts1) {
			p1 = parts1[i]
		}
		if i < len(parts2) {
			p2 = parts2[i]
		}

		if p1 < p2 {
			return -1, nil
		}
		if p1 > p2 {
			return 1, nil
		}
	}

	return 0, nil
}

// parseVersion парсит версию в массив чисел
func parseVersion(v string) []int {
	// Убираем префикс v если есть
	v = strings.TrimPrefix(strings.TrimSpace(v), "v")

	// Разделяем по точкам
	parts := strings.Split(v, ".")
	var result []int

	for _, part := range parts {
		// Извлекаем только числовую часть
		re := regexp.MustCompile(`^\d+`)
		match := re.FindString(part)
		if match != "" {
			num, err := strconv.Atoi(match)
			if err == nil {
				result = append(result, num)
			}
		}
	}

	return result
}
