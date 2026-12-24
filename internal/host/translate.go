package host

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"time"

	"github.com/9Ashwin/redcat/internal/modules/translate"
)

const maxTranslateBody = 1 << 20

func (s *Server) handleTranslate(w http.ResponseWriter, r *http.Request) {
	if s.translator == nil {
		writeError(w, http.StatusServiceUnavailable, translate.CodeUnavailable, "翻译服务未初始化")
		return
	}
	var request translate.Request
	decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxTranslateBody))
	if err := decoder.Decode(&request); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_translate_request", "翻译请求不是有效的 JSON")
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 180*time.Second)
	defer cancel()
	result, err := s.translator.Translate(ctx, request)
	if err != nil {
		writeTranslateError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, result)
}

func writeTranslateError(w http.ResponseWriter, err error) {
	if translateErr, ok := errors.AsType[*translate.Error](err); ok {
		switch translateErr.Code {
		case translate.CodeInvalidProvider, translate.CodeInvalidLanguage, translate.CodeTextTooLong:
			writeError(w, http.StatusBadRequest, translateErr.Code, translateErr.Message)
		case translate.CodeTimeout:
			writeError(w, http.StatusGatewayTimeout, translateErr.Code, translateErr.Message)
		case translate.CodeUnavailable:
			writeError(w, http.StatusServiceUnavailable, translateErr.Code, translateErr.Message)
		default:
			writeError(w, http.StatusBadGateway, translate.CodeFailed, translateErr.Message)
		}
		return
	}
	if errors.Is(err, context.DeadlineExceeded) {
		writeError(w, http.StatusGatewayTimeout, translate.CodeTimeout, "翻译请求超时")
		return
	}
	if errors.Is(err, context.Canceled) {
		writeError(w, http.StatusRequestTimeout, translate.CodeFailed, "翻译请求已取消")
		return
	}
	writeError(w, http.StatusBadGateway, translate.CodeFailed, "翻译失败，请稍后重试")
}
