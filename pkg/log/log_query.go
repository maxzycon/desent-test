package logquery

import (
	"fmt"
	"strings"
	"time"

	"github.com/sirupsen/logrus"
)

func LogQuery(query string, args ...interface{}) (err error) {
	formattedQuery := query
	// Format the query with actual values
	for _, arg := range args {
		var valueStr string
		switch v := arg.(type) {
		case string:
			valueStr = fmt.Sprintf("'%s'", v)
		case nil:
			valueStr = "NULL"
		case *string:
			if v == nil {
				valueStr = "NULL"
			} else {
				valueStr = fmt.Sprintf("'%s'", *v)
			}
		case *int64:
			if v == nil {
				valueStr = "NULL"
			} else {
				valueStr = fmt.Sprintf("%d", *v)
			}
		case *int:
			if v == nil {
				valueStr = "NULL"
			} else {
				valueStr = fmt.Sprintf("%d", *v)
			}
		case *float64:
			if v == nil {
				valueStr = "NULL"
			} else {
				valueStr = fmt.Sprintf("%f", *v)
			}
		case time.Time:
			valueStr = fmt.Sprintf("'%s'", v.Format("2006-01-02 15:04:05"))
		case *time.Time:
			if v == nil {
				valueStr = "NULL"
			} else {
				valueStr = fmt.Sprintf("'%s'", v.Format("2006-01-02 15:04:05"))
			}
		default:
			valueStr = fmt.Sprintf("%v", v)
		}
		formattedQuery = strings.Replace(formattedQuery, "?", valueStr, 1)
	}

	logrus.Warn("Complete SQL Query:")
	logrus.Warn(formattedQuery)
	return nil
}
