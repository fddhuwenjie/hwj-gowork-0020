package domain

import (
	"fmt"
	"sort"
	"sync"
	"time"
)

// Store 存储接口
type Store interface {
	NextTileID() int
	NextDefectID() int
	NextWorkerID() int
	NextBatchID() int
	NextRecordID() int

	SaveTile(tile Tile) error
	GetTile(id int) (Tile, error)
	ListTiles() []Tile

	SaveDefect(defect Defect) error
	ListDefects() []Defect

	SaveWorker(worker Worker) error
	GetWorker(id int) (Worker, error)
	ListWorkers() []Worker

	SaveBatch(batch RepairBatch) error
	GetBatch(id int) (RepairBatch, error)
	ListBatches() []RepairBatch
	UpdateBatch(batch RepairBatch) error

	SaveRecord(record ProcessRecord) error
	ListRecordsByBatch(batchID int) []ProcessRecord
}

// Service 业务服务
type Service struct {
	store Store
	mu    sync.Mutex // 保护并发操作
}

func NewService(store Store) *Service {
	return &Service{store: store}
}

// CreateTile 创建瓦件
func (s *Service) CreateTile(name, location string) (Tile, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if name == "" {
		return Tile{}, ErrInvalidRequest
	}
	tile := Tile{
		ID:       s.store.NextTileID(),
		Name:     name,
		Location: location,
	}
	if err := s.store.SaveTile(tile); err != nil {
		return Tile{}, err
	}
	return tile, nil
}

// AddDefect 记录病害
func (s *Service) AddDefect(tileID int, description string) (Defect, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, err := s.store.GetTile(tileID); err != nil {
		return Defect{}, ErrTileNotFound
	}
	if description == "" {
		return Defect{}, ErrInvalidRequest
	}
	defect := Defect{
		ID:          s.store.NextDefectID(),
		TileID:      tileID,
		Description: description,
		FoundAt:     time.Now(),
	}
	if err := s.store.SaveDefect(defect); err != nil {
		return Defect{}, err
	}
	return defect, nil
}

// CreateWorker 创建人员
func (s *Service) CreateWorker(name string) (Worker, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if name == "" {
		return Worker{}, ErrInvalidRequest
	}
	worker := Worker{
		ID:   s.store.NextWorkerID(),
		Name: name,
	}
	if err := s.store.SaveWorker(worker); err != nil {
		return Worker{}, err
	}
	return worker, nil
}

// CreateBatch 创建批次
func (s *Service) CreateBatch(name string, workerIDs []int) (RepairBatch, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if name == "" {
		return RepairBatch{}, ErrInvalidRequest
	}
	// 校验人员存在
	for _, wid := range workerIDs {
		if _, err := s.store.GetWorker(wid); err != nil {
			return RepairBatch{}, ErrWorkerNotFound
		}
	}
	batch := RepairBatch{
		ID:        s.store.NextBatchID(),
		Name:      name,
		WorkerIDs: workerIDs,
		Open:      true,
		CreatedAt: time.Now(),
		Tiles:     make(map[int]*TileState),
	}
	if err := s.store.SaveBatch(batch); err != nil {
		return RepairBatch{}, err
	}
	return batch, nil
}

// AddTilesToBatch 添加瓦件到批次
func (s *Service) AddTilesToBatch(batchID int, tileIDs []int) (RepairBatch, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	batch, err := s.store.GetBatch(batchID)
	if err != nil {
		return RepairBatch{}, ErrBatchNotFound
	}
	if !batch.Open {
		return RepairBatch{}, ErrBatchAlreadyClosed
	}
	// 检查每个瓦件是否在其他未结束批次中
	for _, tileID := range tileIDs {
		if _, err := s.store.GetTile(tileID); err != nil {
			return RepairBatch{}, ErrTileNotFound
		}
		batches := s.store.ListBatches()
		for _, b := range batches {
			if b.ID != batchID && b.Open {
				if _, exists := b.Tiles[tileID]; exists {
					return RepairBatch{}, ErrTileInActiveBatch
				}
			}
		}
	}
	// 添加瓦件
	for _, tileID := range tileIDs {
		if _, exists := batch.Tiles[tileID]; !exists {
			batch.Tiles[tileID] = &TileState{
				BatchID:     batchID,
				TileID:      tileID,
				CurrentStep: StepCleaning,
				Accepted:    false,
				Records:     []ProcessRecord{},
			}
		}
	}
	if err := s.store.UpdateBatch(batch); err != nil {
		return RepairBatch{}, err
	}
	return batch, nil
}

// RecordProcess 记录工序完成
func (s *Service) RecordProcess(batchID, tileID int, step ProcessStep, result ProcessResult, note string) (ProcessRecord, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	batch, err := s.store.GetBatch(batchID)
	if err != nil {
		return ProcessRecord{}, ErrBatchNotFound
	}
	if !batch.Open {
		return ProcessRecord{}, ErrBatchAlreadyClosed
	}
	state, exists := batch.Tiles[tileID]
	if !exists {
		return ProcessRecord{}, ErrTileNotInBatch
	}
	if state.Accepted {
		return ProcessRecord{}, ErrInvalidProcessOrder
	}
	// 校验步骤有效性
	if step != StepCleaning && step != StepRepair && step != StepMaintenance && step != StepAcceptance {
		return ProcessRecord{}, ErrInvalidStep
	}
	// 校验结果有效性
	if result != ResultSuccess && result != ResultFailure {
		return ProcessRecord{}, ErrInvalidResult
	}
	// 非验收步骤不允许失败
	if step != StepAcceptance && result == ResultFailure {
		return ProcessRecord{}, ErrInvalidResult
	}
	// 校验工序顺序：登记的工序必须与瓦件当前所处工序一致。
	// 验收不合格回到补配阶段时，CurrentStep 已被置为 StepRepair，
	// 因此返工补配同样满足 step == CurrentStep，无需额外放行补配步骤。
	if step != state.CurrentStep {
		return ProcessRecord{}, ErrInvalidProcessOrder
	}
	// 创建记录
	record := ProcessRecord{
		ID:        s.store.NextRecordID(),
		BatchID:   batchID,
		TileID:    tileID,
		Step:      step,
		Result:    result,
		Note:      note,
		Timestamp: time.Now(),
	}
	if err := s.store.SaveRecord(record); err != nil {
		return ProcessRecord{}, err
	}
	// 更新状态
	state.Records = append(state.Records, record)
	switch step {
	case StepCleaning:
		if result == ResultSuccess {
			state.CurrentStep = StepRepair
		}
	case StepRepair:
		if result == ResultSuccess {
			state.CurrentStep = StepMaintenance
		}
	case StepMaintenance:
		if result == ResultSuccess {
			state.CurrentStep = StepAcceptance
		}
	case StepAcceptance:
		if result == ResultSuccess {
			state.CurrentStep = StepAcceptance // 保持但标记合格
			state.Accepted = true
		} else {
			// 验收失败，回到补配阶段
			state.CurrentStep = StepRepair
		}
	}
	if err := s.store.UpdateBatch(batch); err != nil {
		return ProcessRecord{}, err
	}
	return record, nil
}

// GetPendingAcceptance 获取批次中等待验收的瓦件 ID 列表
func (s *Service) GetPendingAcceptance(batchID int) ([]int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	batch, err := s.store.GetBatch(batchID)
	if err != nil {
		return nil, ErrBatchNotFound
	}
	var pending []int
	for tileID, state := range batch.Tiles {
		// 等待验收：当前步骤为验收且尚未验收合格
		if state.CurrentStep == StepAcceptance && !state.Accepted {
			pending = append(pending, tileID)
		}
	}
	sort.Ints(pending)
	return pending, nil
}

// CloseBatch 关闭批次，前提是所有瓦件均验收合格
func (s *Service) CloseBatch(batchID int) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	batch, err := s.store.GetBatch(batchID)
	if err != nil {
		return ErrBatchNotFound
	}
	if !batch.Open {
		return ErrBatchAlreadyClosed
	}
	for _, state := range batch.Tiles {
		if !state.Accepted {
			return ErrBatchNotEmpty
		}
	}
	batch.Open = false
	now := time.Now()
	batch.ClosedAt = &now
	if err := s.store.UpdateBatch(batch); err != nil {
		return err
	}
	return nil
}

// 辅助: 获取批次内瓦件状态
func (s *Service) GetBatchTileState(batchID, tileID int) (*TileState, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	batch, err := s.store.GetBatch(batchID)
	if err != nil {
		return nil, ErrBatchNotFound
	}
	state, exists := batch.Tiles[tileID]
	if !exists {
		return nil, ErrTileNotInBatch
	}
	return state, nil
}

// 辅助: 获取批次详情
func (s *Service) GetBatch(batchID int) (RepairBatch, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.store.GetBatch(batchID)
}

// 辅助: 获取所有瓦件
func (s *Service) ListTiles() []Tile {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.store.ListTiles()
}

// 辅助: 获取所有批次
func (s *Service) ListBatches() []RepairBatch {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.store.ListBatches()
}

// 辅助: 获取所有人员
func (s *Service) ListWorkers() []Worker {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.store.ListWorkers()
}

// 辅助: 获取所有病害
func (s *Service) ListDefects() []Defect {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.store.ListDefects()
}

// 辅助: 获取批次工序记录
func (s *Service) ListBatchRecords(batchID int) []ProcessRecord {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.store.ListRecordsByBatch(batchID)
}

// String 辅助
func (s *Service) String() string {
	return fmt.Sprintf("Service with %d tiles, %d batches", len(s.ListTiles()), len(s.ListBatches()))
}
