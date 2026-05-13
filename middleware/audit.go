package middleware

import (
	"bytes"
	"encoding/json"
	"io/ioutil"
	"time"

	"vehicle-dispatch/config"
	"vehicle-dispatch/models"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type responseBodyWriter struct {
	gin.ResponseWriter
	body *bytes.Buffer
}

func (w responseBodyWriter) Write(b []byte) (int, error) {
	w.body.Write(b)
	return w.ResponseWriter.Write(b)
}

func AuditMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		startTime := time.Now()

		requestID := uuid.New().String()
		c.Set("request_id", requestID)
		c.Header("X-Request-ID", requestID)

		var requestBody []byte
		if c.Request.Body != nil {
			requestBody, _ = ioutil.ReadAll(c.Request.Body)
			c.Request.Body = ioutil.NopCloser(bytes.NewBuffer(requestBody))
		}

		rbw := &responseBodyWriter{
			ResponseWriter: c.Writer,
			body:           &bytes.Buffer{},
		}
		c.Writer = rbw

		c.Next()

		duration := time.Since(startTime).Milliseconds()

		action := getAction(c.Request.Method, c.FullPath())
		module := getModule(c.FullPath())

		var responseBody map[string]interface{}
		var status string
		var errorMsg string

		if rbw.body.Len() > 0 {
			json.Unmarshal(rbw.body.Bytes(), &responseBody)
			if code, ok := responseBody["code"].(float64); ok {
				if code >= 200 && code < 300 {
					status = "success"
				} else {
					status = "error"
					if msg, ok := responseBody["message"].(string); ok {
						errorMsg = msg
					}
				}
			}
		}

		userID, _ := c.Get("user_id")
		userName, _ := c.Get("user_name")

		userIDStr := ""
		if u, ok := userID.(string); ok {
			userIDStr = u
		}

		userNameStr := ""
		if u, ok := userName.(string); ok {
			userNameStr = u
		}

		resourceID, _ := c.Get("resource_id")
		resourceIDStr := ""
		if rid, ok := resourceID.(uuid.UUID); ok {
			resourceIDStr = rid.String()
		} else if rid, ok := resourceID.(string); ok {
			resourceIDStr = rid
		}

		auditLog := models.AuditLog{
			UserID:     userIDStr,
			UserName:   userNameStr,
			Action:     action,
			Module:     module,
			ResourceID: resourceIDStr,
			RequestID:  requestID,
			IPAddress:  c.ClientIP(),
			UserAgent:  c.Request.UserAgent(),
			Method:     c.Request.Method,
			Path:       c.FullPath(),
			Before:     string(requestBody),
			After:      rbw.body.String(),
			Status:     status,
			ErrorMsg:   errorMsg,
			Duration:   duration,
			CreatedAt:  time.Now(),
		}

		go func() {
			defer func() {
				if r := recover(); r != nil {
					// 忽略审计日志记录错误，不影响主业务流程
				}
			}()
			if config.DB != nil {
				config.DB.Create(&auditLog)
			}
		}()
	}
}

func getAction(method, path string) string {
	switch method {
	case "GET":
		if path == "/api/v1/audit-logs" || path == "/api/v1/audit-logs/:id" {
			return "query_audit_log"
		}
		return "query"
	case "POST":
		return "create"
	case "PUT", "PATCH":
		return "update"
	case "DELETE":
		return "delete"
	default:
		return "other"
	}
}

func getModule(path string) string {
	if len(path) < 8 {
		return "other"
	}
	modulePath := path[8:]

	for i, c := range modulePath {
		if c == '/' {
			modulePath = modulePath[:i]
			break
		}
	}

	moduleMap := map[string]string{
		"vehicles":           "vehicle",
		"drivers":            "driver",
		"dispatch-orders":    "dispatch_order",
		"usage-records":      "usage_record",
		"inspections":        "return_inspection",
		"damages":            "damage_record",
		"compensations":      "compensation_record",
		"violations":         "violation_record",
		"audit-logs":         "audit_log",
		"dispatch":           "dispatch",
		"return":             "return",
		"overdue-query":      "overdue_query",
		"overmileage-query":  "overmileage_query",
	}

	if module, ok := moduleMap[modulePath]; ok {
		return module
	}
	return "other"
}
