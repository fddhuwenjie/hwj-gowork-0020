package httpapi

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"

	"tile-repair/internal/domain"
)

// Handler HTTP 处理器
type Handler struct {
	service *domain.Service
}

func NewHandler(service *domain.Service) *Handler {
	return &Handler{service: service}
}

// ServeHTTP 实现 http.Handler
func (h *Handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	// 简单路由
	path := strings.Trim(r.URL.Path, "/")
	parts := strings.Split(path, "/")

	switch {
	case path == "tiles" && r.Method == http.MethodPost:
		h.createTile(w, r)
	case path == "defects" && r.Method == http.MethodPost:
		h.addDefect(w, r)
	case path == "workers" && r.Method == http.MethodPost:
		h.createWorker(w, r)
	case path == "batches" && r.Method == http.MethodPost:
		h.createBatch(w, r)
	case len(parts) == 3 && parts[0] == "batches" && parts[2] == "tiles" && r.Method == http.MethodPost:
		batchID, err := strconv.Atoi(parts[1])
		if err != nil {
			h.writeError(w, http.StatusBadRequest, "无效批次ID")
			return
		}
		h.addTilesToBatch(w, r, batchID)
	case len(parts) == 3 && parts[0] == "batches" && parts[2] == "process" && r.Method == http.MethodPost:
		batchID, err := strconv.Atoi(parts[1])
		if err != nil {
			h.writeError(w, http.StatusBadRequest, "无效批次ID")
			return
		}
		h.recordProcess(w, r, batchID)
	case len(parts) == 3 && parts[0] == "batches" && parts[2] == "pending" && r.Method == http.MethodGet:
		batchID, err := strconv.Atoi(parts[1])
		if err != nil {
			h.writeError(w, http.StatusBadRequest, "无效批次ID")
			return
		}
		h.getPending(w, r, batchID)
	case len(parts) == 3 && parts[0] == "batches" && parts[2] == "close" && r.Method == http.MethodPost:
		batchID, err := strconv.Atoi(parts[1])
		if err != nil {
			h.writeError(w, http.StatusBadRequest, "无效批次ID")
			return
		}
		h.closeBatch(w, r, batchID)
	default:
		h.writeError(w, http.StatusNotFound, "接口不存在")
	}
}

func (h *Handler) writeJSON(w http.ResponseWriter, status int, data interface{}) {
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}

func (h *Handler) writeError(w http.ResponseWriter, status int, msg string) {
	h.writeJSON(w, status, map[string]string{"error": msg})
}
