package logger

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
)

// 颜色
const (
	colorReset  = "\033[0m"
	colorRed    = "\033[31m"
	colorGreen  = "\033[32m"
	colorYellow = "\033[33m"
	colorBlue   = "\033[34m"
	colorGray   = "\033[90m"
)

// Logger 简易结构化日志（可替换为 zap/logrus 等）
type Logger struct {
	level string
}

var defaultLogger = &Logger{level: "info"}

// SetLevel 设置日志级别
func SetLevel(level string) {
	defaultLogger.level = level
}

func (l *Logger) shouldLog(level string) bool {
	levels := map[string]int{"debug": 0, "info": 1, "warn": 2, "error": 3}
	cur, ok1 := levels[l.level]
	target, ok2 := levels[level]
	if !ok1 || !ok2 {
		return true
	}
	return target >= cur
}

func (l *Logger) log(level, color, format string, args ...interface{}) {
	if !l.shouldLog(level) {
		return
	}
	msg := fmt.Sprintf(format, args...)
	// 调用位置：跳过本方法(log)与包级包装函数(Info/Warn/Error/Debug)，取用户实际调用点
	loc := ""
	if _, file, line, ok := runtime.Caller(2); ok {
		loc = filepath.Base(file) + ":" + strconv.Itoa(line)
	}
	fmt.Fprintf(os.Stdout, "%s[%s]%s [%s] %s\n",
		color, time.Now().Format("2006-01-02 15:04:05"), colorReset, loc, msg)
}

// Debug 调试日志
func Debug(format string, args ...interface{}) {
	defaultLogger.log("debug", colorGray, format, args...)
}

// Info 信息日志
func Info(format string, args ...interface{}) {
	defaultLogger.log("info", colorBlue, format, args...)
}

// Warn 警告日志
func Warn(format string, args ...interface{}) {
	defaultLogger.log("warn", colorYellow, format, args...)
}

// Error 错误日志
func Error(format string, args ...interface{}) {
	defaultLogger.log("error", colorRed, format, args...)
}

// GinLogger Gin 请求日志中间件
func GinLogger() gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		path := c.Request.URL.Path
		method := c.Request.Method

		c.Next()

		latency := time.Since(start)
		status := c.Writer.Status()

		var color string
		switch {
		case status >= 500:
			color = colorRed
		case status >= 400:
			color = colorYellow
		case status >= 300:
			color = colorGray
		default:
			color = colorGreen
		}

		fmt.Fprintf(os.Stdout, "%s[%s]%s %s %s %s %d %s\n",
			color,
			start.Format("15:04:05"),
			colorReset,
			colorGreen+method+colorReset,
			path,
			colorGray+latency.String()+colorReset,
			status,
			"",
		)
	}
}
