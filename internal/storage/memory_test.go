package storage

import (
	"testing"

	"tile-repair/internal/domain"
)

func TestMemoryStoreBasic(t *testing.T) {
	store := NewMemoryStore()

	// 测试瓦件
	id := store.NextTileID()
	if id != 1 {
		t.Fatalf("期望 id 1, 得到 %d", id)
	}
	tile := domain.Tile{ID: id, Name: "测试"}
	if err := store.SaveTile(tile); err != nil {
		t.Fatal(err)
	}
	got, err := store.GetTile(id)
	if err != nil {
		t.Fatal(err)
	}
	if got.Name != "测试" {
		t.Fatalf("期望名称'测试', 得到 %s", got.Name)
	}

	// 测试批次
	bid := store.NextBatchID()
	batch := domain.RepairBatch{ID: bid, Name: "批次", Open: true, Tiles: make(map[int]*domain.TileState)}
	if err := store.SaveBatch(batch); err != nil {
		t.Fatal(err)
	}
	gotBatch, err := store.GetBatch(bid)
	if err != nil {
		t.Fatal(err)
	}
	if !gotBatch.Open {
		t.Fatal("批次应为打开状态")
	}
	// 更新
	gotBatch.Open = false
	if err := store.UpdateBatch(gotBatch); err != nil {
		t.Fatal(err)
	}
	updated, _ := store.GetBatch(bid)
	if updated.Open {
		t.Fatal("批次应关闭")
	}
}
