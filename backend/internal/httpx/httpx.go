package httpx

import (
	"encoding/json"
	"errors"
	"io"
	"log"
	"net/http"
)

// Body 是统一的 JSON 响应结构：code 为 0 表示成功。
type Body struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
	Data    any    `json:"data,omitempty"`
}

// AppError 携带 HTTP 状态码的业务错误。
type AppError struct {
	Status  int
	Message string
}

func (e *AppError) Error() string { return e.Message }

// NewAppError 创建业务错误，code 与服务状态码一致。
func NewAppError(status int, msg string) *AppError {
	return &AppError{Status: status, Message: msg}
}

// ErrBadRequest 返回 400。
func ErrBadRequest(msg string) *AppError {
	return NewAppError(http.StatusBadRequest, msg)
}

// ErrNotFound 返回 404。
func ErrNotFound(msg string) *AppError {
	if msg == "" {
		msg = "记录不存在"
	}
	return NewAppError(http.StatusNotFound, msg)
}

// ErrConflict 返回 409。
func ErrConflict(msg string) *AppError {
	return NewAppError(http.StatusConflict, msg)
}

// WriteJSON 输出统一结构的 JSON。
func WriteJSON(w http.ResponseWriter, status int, code int, message string, data any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(Body{Code: code, Message: message, Data: data})
}

// WriteOK 输出成功响应。
func WriteOK(w http.ResponseWriter, data any) {
	WriteJSON(w, http.StatusOK, 0, "ok", data)
}

// WriteError 根据 err 输出错误响应。
func WriteError(w http.ResponseWriter, err error) {
	var appErr *AppError
	if errors.As(err, &appErr) {
		WriteJSON(w, appErr.Status, appErr.Status, appErr.Message, nil)
		return
	}
	log.Printf("internal error: %v", err)
	WriteJSON(w, http.StatusInternalServerError, http.StatusInternalServerError, "服务器内部错误", nil)
}

// DecodeJSON 解析请求体（限制 4MB）。
func DecodeJSON(r *http.Request, dst any) error {
	r.Body = http.MaxBytesReader(nil, r.Body, 4<<20)
	dec := json.NewDecoder(r.Body)
	if err := dec.Decode(dst); err != nil {
		if errors.Is(err, io.EOF) {
			return ErrBadRequest("请求体不能为空")
		}
		return ErrBadRequest("请求体格式错误: " + err.Error())
	}
	return nil
}