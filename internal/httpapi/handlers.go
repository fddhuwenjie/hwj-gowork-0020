package httpapi

import (
	"encoding/json"
	"net/http"

	"tile-repair/internal/domain"
)

// 请求结构
type createTileRequest struct {
	Name     string `json:"name"`
	Location string `json:"location"`
}

type addDefectRequest struct {
	TileID      int    `json:"tile_id"`
	Description string `json:"description"`
}

type createWorkerRequest struct {
	Name string `json:"name"`
}

type createBatchRequest struct {
	Name      string `json:"name"`
	WorkerIDs []int  `json:"worker_ids"`
}

type addTilesRequest struct {
	TileIDs []int `json:"tile_ids"`
}

type processRequest struct {
	TileID int                `json:"tile_id"`
	Step   domain.ProcessStep `json:"step"`
	Result domain.ProcessResult `json:"result"`
	Note   string             `json:"note"`
}

func (h *Handler) createTile(w http.ResponseWriter, r *http.Request) {
	var req createTileRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.writeError(w, http.StatusBadRequest, "请求体格式错误")
		return
	}
	tile, err := h.service.CreateTile(req.Name, req.Location)
	if err != nil {
		h.writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	h.writeJSON(w, http.StatusCreated, tile)
}

func (h *Handler) addDefect(w http.ResponseWriter, r *http.Request) {
	var req addDefectRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.writeError(w, http.StatusBadRequest, "请求体格式错误")
		return
	}
	defect, err := h.service.AddDefect(req.TileID, req.Description)
	if err != nil {
		h.writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	h.writeJSON(w, http.StatusCreated, defect)
}

func (h *Handler) createWorker(w http.ResponseWriter, r *http.Request) {
	var req createWorkerRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.writeError(w, http.StatusBadRequest, "请求体格式错误")
		return
	}
	worker, err := h.service.CreateWorker(req.Name)
	if err != nil {
		h.writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	h.writeJSON(w, http.StatusCreated, worker)
}

func (h *Handler) createBatch(w http.ResponseWriter, r *http.Request) {
	var req createBatchRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.writeError(w, http.StatusBadRequest, "请求体格式错误")
		return
	}
	batch, err := h.service.CreateBatch(req.Name, req.WorkerIDs)
	if err != nil {
		h.writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	h.writeJSON(w, http.StatusCreated, batch)
}

func (h *Handler) addTilesToBatch(w http.ResponseWriter, r *http.Request, batchID int) {
	var req addTilesRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.writeError(w, http.StatusBadRequest, "请求体格式错误")
		return
	}
	batch, err := h.service.AddTilesToBatch(batchID, req.TileIDs)
	if err != nil {
		h.writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	h.writeJSON(w, http.StatusOK, batch)
}

func (h *Handler) recordProcess(w http.ResponseWriter, r *http.Request, batchID int) {
	var req processRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.writeError(w, http.StatusBadRequest, "请求体格式错误")
		return
	}
	record, err := h.service.RecordProcess(batchID, req.TileID, req.Step, req.Result, req.Note)
	if err != nil {
		h.writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	h.writeJSON(w, http.StatusOK, record)
}

func (h *Handler) getPending(w http.ResponseWriter, r *http.Request, batchID int) {
	pending, err := h.service.GetPendingAcceptance(batchID)
	if err != nil {
		h.writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	h.writeJSON(w, http.StatusOK, map[string][]int{"pending_tile_ids": pending})
}

func (h *Handler) closeBatch(w http.ResponseWriter, r *http.Request, batchID int) {
	if err := h.service.CloseBatch(batchID); err != nil {
		h.writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	h.writeJSON(w, http.StatusOK, map[string]string{"status": "closed"})
}
