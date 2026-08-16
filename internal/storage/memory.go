package storage

import (
	"sync"

	"tile-repair/internal/domain"
)

// MemoryStore 内存存储实现
type MemoryStore struct {
	mu           sync.RWMutex
	tiles        map[int]domain.Tile
	defects      map[int]domain.Defect
	workers      map[int]domain.Worker
	batches      map[int]domain.RepairBatch
	records      map[int]domain.ProcessRecord
	nextTileID   int
	nextDefectID int
	nextWorkerID int
	nextBatchID  int
	nextRecordID int
}

func NewMemoryStore() *MemoryStore {
	return &MemoryStore{
		tiles:        make(map[int]domain.Tile),
		defects:      make(map[int]domain.Defect),
		workers:      make(map[int]domain.Worker),
		batches:      make(map[int]domain.RepairBatch),
		records:      make(map[int]domain.ProcessRecord),
		nextTileID:   1,
		nextDefectID: 1,
		nextWorkerID: 1,
		nextBatchID:  1,
		nextRecordID: 1,
	}
}

func (m *MemoryStore) NextTileID() int {
	m.mu.Lock()
	defer m.mu.Unlock()
	id := m.nextTileID
	m.nextTileID++
	return id
}

func (m *MemoryStore) NextDefectID() int {
	m.mu.Lock()
	defer m.mu.Unlock()
	id := m.nextDefectID
	m.nextDefectID++
	return id
}

func (m *MemoryStore) NextWorkerID() int {
	m.mu.Lock()
	defer m.mu.Unlock()
	id := m.nextWorkerID
	m.nextWorkerID++
	return id
}

func (m *MemoryStore) NextBatchID() int {
	m.mu.Lock()
	defer m.mu.Unlock()
	id := m.nextBatchID
	m.nextBatchID++
	return id
}

func (m *MemoryStore) NextRecordID() int {
	m.mu.Lock()
	defer m.mu.Unlock()
	id := m.nextRecordID
	m.nextRecordID++
	return id
}

func (m *MemoryStore) SaveTile(tile domain.Tile) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.tiles[tile.ID] = tile
	return nil
}

func (m *MemoryStore) GetTile(id int) (domain.Tile, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	tile, ok := m.tiles[id]
	if !ok {
		return domain.Tile{}, domain.ErrTileNotFound
	}
	return tile, nil
}

func (m *MemoryStore) ListTiles() []domain.Tile {
	m.mu.RLock()
	defer m.mu.RUnlock()
	result := make([]domain.Tile, 0, len(m.tiles))
	for _, t := range m.tiles {
		result = append(result, t)
	}
	return result
}

func (m *MemoryStore) SaveDefect(defect domain.Defect) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.defects[defect.ID] = defect
	return nil
}

func (m *MemoryStore) ListDefects() []domain.Defect {
	m.mu.RLock()
	defer m.mu.RUnlock()
	result := make([]domain.Defect, 0, len(m.defects))
	for _, d := range m.defects {
		result = append(result, d)
	}
	return result
}

func (m *MemoryStore) SaveWorker(worker domain.Worker) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.workers[worker.ID] = worker
	return nil
}

func (m *MemoryStore) GetWorker(id int) (domain.Worker, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	worker, ok := m.workers[id]
	if !ok {
		return domain.Worker{}, domain.ErrWorkerNotFound
	}
	return worker, nil
}

func (m *MemoryStore) ListWorkers() []domain.Worker {
	m.mu.RLock()
	defer m.mu.RUnlock()
	result := make([]domain.Worker, 0, len(m.workers))
	for _, w := range m.workers {
		result = append(result, w)
	}
	return result
}

func (m *MemoryStore) SaveBatch(batch domain.RepairBatch) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.batches[batch.ID] = cloneBatch(batch)
	return nil
}

func (m *MemoryStore) GetBatch(id int) (domain.RepairBatch, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	batch, ok := m.batches[id]
	if !ok {
		return domain.RepairBatch{}, domain.ErrBatchNotFound
	}
	return cloneBatch(batch), nil
}

func (m *MemoryStore) ListBatches() []domain.RepairBatch {
	m.mu.RLock()
	defer m.mu.RUnlock()
	result := make([]domain.RepairBatch, 0, len(m.batches))
	for _, b := range m.batches {
		result = append(result, cloneBatch(b))
	}
	return result
}

func (m *MemoryStore) UpdateBatch(batch domain.RepairBatch) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.batches[batch.ID] = cloneBatch(batch)
	return nil
}

func cloneBatch(batch domain.RepairBatch) domain.RepairBatch {
	copyBatch := batch
	copyBatch.WorkerIDs = append([]int(nil), batch.WorkerIDs...)
	if batch.ClosedAt != nil {
		closedAt := *batch.ClosedAt
		copyBatch.ClosedAt = &closedAt
	}
	copyBatch.Tiles = make(map[int]*domain.TileState, len(batch.Tiles))
	for tileID, state := range batch.Tiles {
		if state == nil {
			copyBatch.Tiles[tileID] = nil
			continue
		}
		copyState := *state
		copyState.Records = append([]domain.ProcessRecord(nil), state.Records...)
		copyBatch.Tiles[tileID] = &copyState
	}
	return copyBatch
}

func (m *MemoryStore) SaveRecord(record domain.ProcessRecord) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.records[record.ID] = record
	return nil
}

func (m *MemoryStore) ListRecordsByBatch(batchID int) []domain.ProcessRecord {
	m.mu.RLock()
	defer m.mu.RUnlock()
	result := make([]domain.ProcessRecord, 0)
	for _, r := range m.records {
		if r.BatchID == batchID {
			result = append(result, r)
		}
	}
	return result
}
