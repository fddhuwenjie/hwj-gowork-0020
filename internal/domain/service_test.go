package domain_test

import (
	"testing"

	. "tile-repair/internal/domain"
	"tile-repair/internal/storage"
)

func newTestService() *Service {
	store := storage.NewMemoryStore()
	return NewService(store)
}

func setupBatch(t *testing.T, s *Service) (int, int, int) {
	// 创建瓦件
	tile, err := s.CreateTile("测试瓦", "位置")
	if err != nil {
		t.Fatal(err)
	}
	// 创建人员
	worker, err := s.CreateWorker("测试人员")
	if err != nil {
		t.Fatal(err)
	}
	// 创建批次
	batch, err := s.CreateBatch("测试批次", []int{worker.ID})
	if err != nil {
		t.Fatal(err)
	}
	// 添加瓦件到批次
	batch, err = s.AddTilesToBatch(batch.ID, []int{tile.ID})
	if err != nil {
		t.Fatal(err)
	}
	return batch.ID, tile.ID, worker.ID
}

func TestProcessOrder(t *testing.T) {
	s := newTestService()
	batchID, tileID, _ := setupBatch(t, s)

	// 跳过清理直接补配，应失败
	_, err := s.RecordProcess(batchID, tileID, StepRepair, ResultSuccess, "")
	if err != ErrInvalidProcessOrder {
		t.Fatalf("期望 ErrInvalidProcessOrder, 得到 %v", err)
	}

	// 正确顺序：清理
	_, err = s.RecordProcess(batchID, tileID, StepCleaning, ResultSuccess, "清理完成")
	if err != nil {
		t.Fatal(err)
	}
	// 补配
	_, err = s.RecordProcess(batchID, tileID, StepRepair, ResultSuccess, "补配完成")
	if err != nil {
		t.Fatal(err)
	}
	// 养护
	_, err = s.RecordProcess(batchID, tileID, StepMaintenance, ResultSuccess, "养护完成")
	if err != nil {
		t.Fatal(err)
	}
	// 验收合格
	_, err = s.RecordProcess(batchID, tileID, StepAcceptance, ResultSuccess, "验收合格")
	if err != nil {
		t.Fatal(err)
	}
	// 再试图清理应失败（顺序不对）
	_, err = s.RecordProcess(batchID, tileID, StepCleaning, ResultSuccess, "")
	if err != ErrInvalidProcessOrder {
		t.Fatalf("期望 ErrInvalidProcessOrder, 得到 %v", err)
	}
}

func TestDuplicateAssignment(t *testing.T) {
	s := newTestService()
	// 创建两个瓦件
	tile1, _ := s.CreateTile("瓦1", "")
	tile2, _ := s.CreateTile("瓦2", "")
	worker, _ := s.CreateWorker("人员")
	batch1, _ := s.CreateBatch("批次1", []int{worker.ID})
	batch2, _ := s.CreateBatch("批次2", []int{worker.ID})
	// 添加 tile1 到 batch1
	_, err := s.AddTilesToBatch(batch1.ID, []int{tile1.ID})
	if err != nil {
		t.Fatal(err)
	}
	// 尝试 tile1 添加到 batch2，应失败
	_, err = s.AddTilesToBatch(batch2.ID, []int{tile1.ID})
	if err != ErrTileInActiveBatch {
		t.Fatalf("期望 ErrTileInActiveBatch, 得到 %v", err)
	}
	// 关闭 batch1 后，可以添加
	// 先让 batch1 中 tile1 完成全部工序并验收合格，然后关闭 batch1
	_, err = s.RecordProcess(batch1.ID, tile1.ID, StepCleaning, ResultSuccess, "")
	if err != nil {
		t.Fatal(err)
	}
	_, err = s.RecordProcess(batch1.ID, tile1.ID, StepRepair, ResultSuccess, "")
	if err != nil {
		t.Fatal(err)
	}
	_, err = s.RecordProcess(batch1.ID, tile1.ID, StepMaintenance, ResultSuccess, "")
	if err != nil {
		t.Fatal(err)
	}
	_, err = s.RecordProcess(batch1.ID, tile1.ID, StepAcceptance, ResultSuccess, "")
	if err != nil {
		t.Fatal(err)
	}
	if err := s.CloseBatch(batch1.ID); err != nil {
		t.Fatal(err)
	}
	// 现在 tile1 可以添加到 batch2
	_, err = s.AddTilesToBatch(batch2.ID, []int{tile1.ID})
	if err != nil {
		t.Fatal(err)
	}
	// 同时 tile2 依然可以添加
	_, err = s.AddTilesToBatch(batch2.ID, []int{tile2.ID})
	if err != nil {
		t.Fatal(err)
	}
}

func TestReworkRecord(t *testing.T) {
	s := newTestService()
	batchID, tileID, _ := setupBatch(t, s)

	// 完成清理、补配、养护
	if _, err := s.RecordProcess(batchID, tileID, StepCleaning, ResultSuccess, ""); err != nil {
		t.Fatal(err)
	}
	if _, err := s.RecordProcess(batchID, tileID, StepRepair, ResultSuccess, ""); err != nil {
		t.Fatal(err)
	}
	if _, err := s.RecordProcess(batchID, tileID, StepMaintenance, ResultSuccess, ""); err != nil {
		t.Fatal(err)
	}
	// 验收失败
	_, err := s.RecordProcess(batchID, tileID, StepAcceptance, ResultFailure, "不合格")
	if err != nil {
		t.Fatal(err)
	}
	// 当前步骤应回到补配
	state, err := s.GetBatchTileState(batchID, tileID)
	if err != nil {
		t.Fatal(err)
	}
	if state.CurrentStep != StepRepair {
		t.Fatalf("期望步骤补配, 得到 %s", state.CurrentStep)
	}
	// 重新补配、养护、验收成功
	if _, err := s.RecordProcess(batchID, tileID, StepRepair, ResultSuccess, "重新补配"); err != nil {
		t.Fatal(err)
	}
	if _, err := s.RecordProcess(batchID, tileID, StepMaintenance, ResultSuccess, "重新养护"); err != nil {
		t.Fatal(err)
	}
	if _, err := s.RecordProcess(batchID, tileID, StepAcceptance, ResultSuccess, "验收合格"); err != nil {
		t.Fatal(err)
	}
	// 验证记录数：清理1，补配2（第一次+返工），养护2，验收2（失败+成功）= 7条
	records := s.ListBatchRecords(batchID)
	if len(records) != 7 {
		t.Fatalf("期望 7 条记录, 得到 %d", len(records))
	}
	// 验证失败记录存在
	foundFailure := false
	for _, r := range records {
		if r.Step == StepAcceptance && r.Result == ResultFailure {
			foundFailure = true
		}
	}
	if !foundFailure {
		t.Fatal("未找到验收失败记录")
	}
}

func TestBatchCloseCondition(t *testing.T) {
	s := newTestService()
	batchID, tileID, _ := setupBatch(t, s)

	// 未完成工序，关闭应失败
	if err := s.CloseBatch(batchID); err != ErrBatchNotEmpty {
		t.Fatalf("期望 ErrBatchNotEmpty, 得到 %v", err)
	}

	// 完成到养护但未验收
	_, _ = s.RecordProcess(batchID, tileID, StepCleaning, ResultSuccess, "")
	_, _ = s.RecordProcess(batchID, tileID, StepRepair, ResultSuccess, "")
	_, _ = s.RecordProcess(batchID, tileID, StepMaintenance, ResultSuccess, "")
	if err := s.CloseBatch(batchID); err != ErrBatchNotEmpty {
		t.Fatalf("期望 ErrBatchNotEmpty, 得到 %v", err)
	}

	// 验收不合格回到补配，仍然不能关闭
	_, _ = s.RecordProcess(batchID, tileID, StepAcceptance, ResultFailure, "")
	if err := s.CloseBatch(batchID); err != ErrBatchNotEmpty {
		t.Fatalf("期望 ErrBatchNotEmpty, 得到 %v", err)
	}

	// 重新补配、养护、验收合格
	_, _ = s.RecordProcess(batchID, tileID, StepRepair, ResultSuccess, "")
	_, _ = s.RecordProcess(batchID, tileID, StepMaintenance, ResultSuccess, "")
	_, _ = s.RecordProcess(batchID, tileID, StepAcceptance, ResultSuccess, "")
	if err := s.CloseBatch(batchID); err != nil {
		t.Fatalf("关闭批次应成功, 得到 %v", err)
	}
	// 再次关闭应失败
	if err := s.CloseBatch(batchID); err != ErrBatchAlreadyClosed {
		t.Fatalf("期望 ErrBatchAlreadyClosed, 得到 %v", err)
	}
}

func TestPendingAcceptance(t *testing.T) {
	s := newTestService()
	batchID, tileID, _ := setupBatch(t, s)

	// 初始无等待验收
	pending, _ := s.GetPendingAcceptance(batchID)
	if len(pending) != 0 {
		t.Fatalf("期望 0 个待验收, 得到 %d", len(pending))
	}

	// 完成清理、补配、养护，进入待验收
	_, _ = s.RecordProcess(batchID, tileID, StepCleaning, ResultSuccess, "")
	_, _ = s.RecordProcess(batchID, tileID, StepRepair, ResultSuccess, "")
	_, _ = s.RecordProcess(batchID, tileID, StepMaintenance, ResultSuccess, "")
	pending, _ = s.GetPendingAcceptance(batchID)
	if len(pending) != 1 || pending[0] != tileID {
		t.Fatalf("期望待验收瓦件 %d, 得到 %v", tileID, pending)
	}

	// 验收失败，回到补配，不再待验收
	_, _ = s.RecordProcess(batchID, tileID, StepAcceptance, ResultFailure, "")
	pending, _ = s.GetPendingAcceptance(batchID)
	if len(pending) != 0 {
		t.Fatalf("期望 0 个待验收, 得到 %d", len(pending))
	}

	// 重新补配、养护，再次待验收
	_, _ = s.RecordProcess(batchID, tileID, StepRepair, ResultSuccess, "")
	_, _ = s.RecordProcess(batchID, tileID, StepMaintenance, ResultSuccess, "")
	pending, _ = s.GetPendingAcceptance(batchID)
	if len(pending) != 1 || pending[0] != tileID {
		t.Fatalf("期望待验收瓦件 %d, 得到 %v", tileID, pending)
	}

	// 验收合格后不再待验收
	_, _ = s.RecordProcess(batchID, tileID, StepAcceptance, ResultSuccess, "")
	pending, _ = s.GetPendingAcceptance(batchID)
	if len(pending) != 0 {
		t.Fatalf("期望 0 个待验收, 得到 %d", len(pending))
	}
}

// TestPendingAcceptanceMixedTiles 验收合格与待验收瓦件并存时，
// 仅尚未验收合格的瓦件出现在待验收列表中（已验收合格的瓦件不再列出）。
func TestPendingAcceptanceMixedTiles(t *testing.T) {
	s := newTestService()
	worker, err := s.CreateWorker("测试人员")
	if err != nil {
		t.Fatal(err)
	}
	batch, err := s.CreateBatch("混合批次", []int{worker.ID})
	if err != nil {
		t.Fatal(err)
	}

	// 三个瓦件：accepted 将验收合格，pending 将停在待验收阶段
	accepted, err := s.CreateTile("已验收瓦", "位置1")
	if err != nil {
		t.Fatal(err)
	}
	pending, err := s.CreateTile("待验收瓦", "位置2")
	if err != nil {
		t.Fatal(err)
	}
	other, err := s.CreateTile("另一已验收瓦", "位置3")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.AddTilesToBatch(batch.ID, []int{accepted.ID, pending.ID, other.ID}); err != nil {
		t.Fatal(err)
	}

	// 推进 accepted 与 other 到验收合格
	fullyAdvance := func(tileID int) {
		if _, err := s.RecordProcess(batch.ID, tileID, StepCleaning, ResultSuccess, ""); err != nil {
			t.Fatal(err)
		}
		if _, err := s.RecordProcess(batch.ID, tileID, StepRepair, ResultSuccess, ""); err != nil {
			t.Fatal(err)
		}
		if _, err := s.RecordProcess(batch.ID, tileID, StepMaintenance, ResultSuccess, ""); err != nil {
			t.Fatal(err)
		}
		if _, err := s.RecordProcess(batch.ID, tileID, StepAcceptance, ResultSuccess, ""); err != nil {
			t.Fatal(err)
		}
	}
	fullyAdvance(accepted.ID)
	fullyAdvance(other.ID)

	// 推进 pending 到待验收（尚未验收）
	if _, err := s.RecordProcess(batch.ID, pending.ID, StepCleaning, ResultSuccess, ""); err != nil {
		t.Fatal(err)
	}
	if _, err := s.RecordProcess(batch.ID, pending.ID, StepRepair, ResultSuccess, ""); err != nil {
		t.Fatal(err)
	}
	if _, err := s.RecordProcess(batch.ID, pending.ID, StepMaintenance, ResultSuccess, ""); err != nil {
		t.Fatal(err)
	}

	got, err := s.GetPendingAcceptance(batch.ID)
	if err != nil {
		t.Fatal(err)
	}
	// 仅 pending 出现，已验收的 accepted 与 other 不应出现
	if len(got) != 1 || got[0] != pending.ID {
		t.Fatalf("期望待验收瓦件 [%d], 得到 %v", pending.ID, got)
	}
}

func TestAcceptedTileCannotReenterProcess(t *testing.T) {
	s := newTestService()
	batchID, tileID, _ := setupBatch(t, s)
	_, _ = s.RecordProcess(batchID, tileID, StepCleaning, ResultSuccess, "")
	_, _ = s.RecordProcess(batchID, tileID, StepRepair, ResultSuccess, "")
	_, _ = s.RecordProcess(batchID, tileID, StepMaintenance, ResultSuccess, "")
	_, _ = s.RecordProcess(batchID, tileID, StepAcceptance, ResultSuccess, "")
	if _, err := s.RecordProcess(batchID, tileID, StepAcceptance, ResultFailure, "重复验收"); err != ErrInvalidProcessOrder {
		t.Fatalf("已验收合格瓦件不应重新进入工序，实际错误: %v", err)
	}
	state, _ := s.GetBatchTileState(batchID, tileID)
	if !state.Accepted || state.CurrentStep != StepAcceptance {
		t.Fatalf("重复操作不应改变验收结果: %+v", state)
	}
}
