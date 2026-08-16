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

func TestProcessSkipDoesNotAdvance(t *testing.T) {
	// 复现修配批次刚建立、瓦件尚未完成清理即登记补配的越级问题：
	// 登记应被拒绝，且瓦件工序状态不得前进、不得留下记录。
	s := newTestService()
	batchID, tileID, _ := setupBatch(t, s)

	// 批次刚建立，瓦件当前工序为清理
	state, _ := s.GetBatchTileState(batchID, tileID)
	if state.CurrentStep != StepCleaning {
		t.Fatalf("初始工序应为清理, 得到 %s", state.CurrentStep)
	}

	// 未完成清理即登记补配，应失败
	_, err := s.RecordProcess(batchID, tileID, StepRepair, ResultSuccess, "越级补配")
	if err != ErrInvalidProcessOrder {
		t.Fatalf("越级补配期望 ErrInvalidProcessOrder, 得到 %v", err)
	}

	// 状态不得前进：仍处于清理，且未标记合格
	state, _ = s.GetBatchTileState(batchID, tileID)
	if state.CurrentStep != StepCleaning {
		t.Fatalf("越级登记被拒后工序不应前进, 得到 %s", state.CurrentStep)
	}
	if state.Accepted {
		t.Fatal("越级登记被拒后不应标记为合格")
	}

	// 不得留下任何工序记录
	if records := s.ListBatchRecords(batchID); len(records) != 0 {
		t.Fatalf("越级登记被拒后不应留下记录, 得到 %d 条", len(records))
	}

	// 进一步：越级登记养护、验收同样应被拒绝
	for _, bad := range []ProcessStep{StepMaintenance, StepAcceptance} {
		if _, err := s.RecordProcess(batchID, tileID, bad, ResultSuccess, ""); err != ErrInvalidProcessOrder {
			t.Fatalf("越级登记 %s 期望 ErrInvalidProcessOrder, 得到 %v", bad, err)
		}
	}
	state, _ = s.GetBatchTileState(batchID, tileID)
	if state.CurrentStep != StepCleaning {
		t.Fatalf("越级登记被拒后工序仍应为清理, 得到 %s", state.CurrentStep)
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
