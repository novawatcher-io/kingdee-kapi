package request

import (
	"encoding/json"
	"fmt"
	"testing"
)

func TestProcurementJson(t *testing.T) {
	var req GetListRequest
	marshal, err := json.Marshal(req)
	if err != nil {
		return
	}
	fmt.Println(string(marshal))
}
