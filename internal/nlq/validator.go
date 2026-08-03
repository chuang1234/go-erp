package nlq

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

// CoerceParams 按模板参数定义，把模型填的 raw 值转换为有序的参数切片。
// 缺省且非必填时回退到 Default；必填却缺失则返回错误。
func CoerceParams(tpl QueryTemplate, raw map[string]interface{}) ([]interface{}, error) {
	out := make([]interface{}, 0, len(tpl.Params))
	for _, p := range tpl.Params {
		v, ok := raw[p.Name]
		if !ok || v == nil {
			if p.Required {
				return nil, fmt.Errorf("缺少必填参数: %s", p.Name)
			}
			if p.Default != nil {
				out = append(out, p.Default)
			}
			continue
		}
		val, err := coerceOne(p, v)
		if err != nil {
			return nil, err
		}
		out = append(out, val)
	}
	return out, nil
}

func coerceOne(p ParamSpec, v interface{}) (interface{}, error) {
	switch p.Type {
	case ParamInt:
		switch n := v.(type) {
		case float64:
			return int64(n), nil
		case int64:
			return n, nil
		case int:
			return int64(n), nil
		case string:
			i, err := strconv.ParseInt(strings.TrimSpace(n), 10, 64)
			if err != nil {
				return nil, fmt.Errorf("参数 %s 应为整数: %v", p.Name, v)
			}
			return i, nil
		default:
			return nil, fmt.Errorf("参数 %s 类型不支持: %T", p.Name, v)
		}
	case ParamString:
		s, ok := v.(string)
		if !ok {
			return nil, fmt.Errorf("参数 %s 应为字符串", p.Name)
		}
		return s, nil
	case ParamMonth:
		s, ok := v.(string)
		if !ok {
			return nil, fmt.Errorf("参数 %s 应为 YYYY-MM 格式", p.Name)
		}
		if !monthRe.MatchString(s) {
			return nil, fmt.Errorf("参数 %s 格式应为 YYYY-MM，收到: %s", p.Name, s)
		}
		return s, nil
	default:
		return nil, fmt.Errorf("未知参数类型: %s", p.Type)
	}
}

var monthRe = regexp.MustCompile(`^\d{4}-\d{2}$`)

// BuildArgs 拼装最终执行参数：先填入 TenantParams 个 tenant_id，再追加业务参数。
func BuildArgs(tpl QueryTemplate, tenantID int64, params []interface{}) []interface{} {
	n := tpl.TenantParams
	if n <= 0 {
		n = 1
	}
	args := make([]interface{}, 0, n+len(params))
	for i := 0; i < n; i++ {
		args = append(args, tenantID)
	}
	args = append(args, params...)
	return args
}

// IsReadOnlySQL 校验一条 SQL 是否为安全的只读查询（供未来「模型自由写 SQL」阶段使用）。
// 当前阶段查询来自预置只读模板，本函数主要作为防御性兜底。
func IsReadOnlySQL(sql string) error {
	s := strings.TrimSpace(sql)
	// 去掉注释
	s = lineCommentRe.ReplaceAllString(s, " ")
	s = blockCommentRe.ReplaceAllString(s, " ")
	upper := strings.ToUpper(s)

	if strings.Contains(upper, ";") {
		return fmt.Errorf("不允许多条语句")
	}
	for _, kw := range []string{"INSERT", "UPDATE", "DELETE", "DROP", "ALTER", "CREATE", "TRUNCATE", "GRANT", "REVOKE", "MERGE", "REPLACE", "EXEC", "CALL"} {
		if containsWord(upper, kw) {
			return fmt.Errorf("禁止包含写/改操作关键字: %s", kw)
		}
	}
	if !strings.HasPrefix(upper, "SELECT") && !strings.HasPrefix(upper, "WITH") {
		return fmt.Errorf("只允许 SELECT / WITH 查询")
	}
	return nil
}

var (
	lineCommentRe  = regexp.MustCompile(`--[^\n]*`)
	blockCommentRe = regexp.MustCompile(`/\*.*?\*/`)
)

func containsWord(s, word string) bool {
	return regexp.MustCompile(`\b` + regexp.QuoteMeta(word) + `\b`).MatchString(s)
}
