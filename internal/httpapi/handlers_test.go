package httpapi

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"tile-repair/internal/domain"
	"tile-repair/internal/storage"
)

func setupHandler(t *testing.T) *Handler {
	store := storage.NewMemoryStore()
	service := domain.NewService(store)
	return NewHandler(service)
}

func TestCreateTileEndpoint(t *testing.T) {
	h := setupHandler(t)
	body := []byte(`{"name":"测试瓦","location":"位置1"}`)
	req := httptest.NewRequest(http.MethodPost, "/tiles", bytes.NewReader(body))
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusCreated {
		t.Fatalf("期望状态 201, 得到 %d", rec.Code)
	}
	var tile domain.Tile
	if err := json.Unmarshal(rec.Body.Bytes(), &tile); err != nil {
		t.Fatal(err)
	}
	if tile.ID != 1 || tile.Name != "测试瓦" {
		t.Fatalf("返回瓦件不正确: %+v", tile)
	}
}

func TestRecordProcessEndpoint(t *testing.T) {
	h := setupHandler(t)
	// 创建瓦件和批次
	service := h.service
	tile, _ := service.CreateTile("瓦", "")
	worker, _ := service.CreateWorker("人")
	batch, _ := service.CreateBatch("批次", []int{worker.ID})
	service.AddTilesToBatch(batch.ID, []int{tile.ID})

	// 执行清理工序
	body := []byte(`{"tile_id":1,"step":"cleaning","result":"success","note":"ok"}`)
	req := httptest.NewRequest(http.MethodPost, "/batches/1/process", bytes.NewReader(body))
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("期望状态 200, 得到 %d, 响应: %s", rec.Code, rec.Body.String())
	}
	var record domain.ProcessRecord
	if err := json.Unmarshal(rec.Body.Bytes(), &record); err != nil {
		t.Fatal(err)
	}
	if record.Step != domain.StepCleaning {
		t.Fatalf("步骤错误: %s", record.Step)
	}
}
