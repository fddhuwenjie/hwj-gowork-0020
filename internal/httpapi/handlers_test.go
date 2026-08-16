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

func TestProcessSkipRejectedByEndpoint(t *testing.T) {
	// 复现修配批次刚建立、瓦件尚未完成清理即登记补配的越级问题（HTTP 层）：
	// 批次刚建立后直接登记补配应返回 400，且不得让后续工序状态前进。
	h := setupHandler(t)
	service := h.service
	tile, _ := service.CreateTile("瓦", "")
	worker, _ := service.CreateWorker("人")
	batch, _ := service.CreateBatch("批次", []int{worker.ID})
	service.AddTilesToBatch(batch.ID, []int{tile.ID})

	// 未完成清理即登记补配成功，应被拒绝
	body := []byte(`{"tile_id":1,"step":"repair","result":"success","note":"越级补配"}`)
	req := httptest.NewRequest(http.MethodPost, "/batches/1/process", bytes.NewReader(body))
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("越级补配期望 400, 得到 %d, 响应: %s", rec.Code, rec.Body.String())
	}

	// 工序状态不得前进：仍处于清理阶段
	state, _ := service.GetBatchTileState(batch.ID, tile.ID)
	if state.CurrentStep != domain.StepCleaning {
		t.Fatalf("越级登记被拒后工序不应前进, 得到 %s", state.CurrentStep)
	}
	if state.Accepted {
		t.Fatal("越级登记被拒后不应标记为合格")
	}
	if records := service.ListBatchRecords(batch.ID); len(records) != 0 {
		t.Fatalf("越级登记被拒后不应留下记录, 得到 %d 条", len(records))
	}

	// 按正确顺序清理、补配、养护、验收应正常
	for _, step := range []string{"cleaning", "repair", "maintenance", "acceptance"} {
		b := []byte(`{"tile_id":1,"step":"` + step + `","result":"success","note":""}`)
		req := httptest.NewRequest(http.MethodPost, "/batches/1/process", bytes.NewReader(b))
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("正常顺序 %s 期望 200, 得到 %d, 响应: %s", step, rec.Code, rec.Body.String())
		}
	}
	state, _ = service.GetBatchTileState(batch.ID, tile.ID)
	if !state.Accepted {
		t.Fatal("完成全部工序后应验收合格")
	}
}
