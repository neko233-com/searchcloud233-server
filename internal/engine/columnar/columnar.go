package columnar

import (
	"encoding/json"
	"fmt"
	"math"

	"searchcloud233-server/internal/engine/lsm"
)

type ColumnarStore struct {
	db    *lsm.LSM
	index int
}

func NewColumnarStore(db *lsm.LSM) *ColumnarStore {
	return &ColumnarStore{db: db}
}

func (c *ColumnarStore) WriteRow(row map[string]interface{}) {
	for col, val := range row {
		key := []byte(fmt.Sprintf("col:%s:%d", col, c.index))
		data, _ := json.Marshal(val)
		c.db.Put(key, data)
	}
	c.index++
}

func (c *ColumnarStore) Aggregate(col string, op string) float64 {
	var sum, count float64
	for i := 0; i < c.index; i++ {
		key := []byte(fmt.Sprintf("col:%s:%d", col, i))
		if val, ok := c.db.Get(key); ok && val != nil {
			var f float64
			json.Unmarshal(val, &f)
			sum += f
			count++
		}
	}
	switch op {
	case "avg":
		if count == 0 {
			return 0
		}
		return sum / count
	case "sum":
		return sum
	case "count":
		return count
	case "min":
		return math.Inf(-1)
	case "max":
		return math.Inf(1)
	}
	return 0
}
