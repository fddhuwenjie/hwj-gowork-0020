package domain

import "time"

// Tile 瓦件
type Tile struct {
	ID       int    `json:"id"`
	Name     string `json:"name"`
	Location string `json:"location"`
}

// Defect 病害
type Defect struct {
	ID          int       `json:"id"`
	TileID      int       `json:"tile_id"`
	Description string    `json:"description"`
	FoundAt     time.Time `json:"found_at"`
}

// Worker 修配人员
type Worker struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
}

// ProcessStep 工序步骤
type ProcessStep string

const (
	StepCleaning   ProcessStep = "cleaning"   // 清理
	StepRepair     ProcessStep = "repair"     // 补配
	StepMaintenance ProcessStep = "maintenance" // 养护
	StepAcceptance ProcessStep = "acceptance" // 验收
)

// ProcessResult 工序结果
type ProcessResult string

const (
	ResultSuccess ProcessResult = "success"
	ResultFailure ProcessResult = "failure"
)

// ProcessRecord 工序记录
type ProcessRecord struct {
	ID        int           `json:"id"`
	BatchID   int           `json:"batch_id"`
	TileID    int           `json:"tile_id"`
	Step      ProcessStep   `json:"step"`
	Result    ProcessResult `json:"result"`
	Note      string        `json:"note"`
	Timestamp time.Time     `json:"timestamp"`
}

// TileState 批次中瓦件的工序状态
type TileState struct {
	BatchID     int             `json:"batch_id"`
	TileID      int             `json:"tile_id"`
	CurrentStep ProcessStep     `json:"current_step"`
	Accepted    bool            `json:"accepted"`
	Records     []ProcessRecord `json:"records"`
}

// RepairBatch 修配批次
type RepairBatch struct {
	ID        int          `json:"id"`
	Name      string       `json:"name"`
	WorkerIDs []int        `json:"worker_ids"`
	Open      bool         `json:"open"`
	CreatedAt time.Time    `json:"created_at"`
	ClosedAt  *time.Time   `json:"closed_at,omitempty"`
	Tiles     map[int]*TileState `json:"tiles"`
}
