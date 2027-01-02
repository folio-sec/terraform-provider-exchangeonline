package types

import (
	"encoding/json"
	"fmt"
	"math"
)

// intSliceFromBytes converts []byte to []int for JSON serialization
// Exchange API expects byte data as an integer array, not base64.
type intSliceFromBytes []byte

func (b intSliceFromBytes) MarshalJSON() ([]byte, error) {
	if b == nil {
		return []byte("null"), nil
	}
	arr := make([]int, len(b))
	for i, v := range b {
		arr[i] = int(v)
	}
	return json.Marshal(arr)
}

// ExchangeByteArray represents the Exchange ByteArrayType format for FileData.
type ExchangeByteArray struct {
	Data []byte
}

func (b ExchangeByteArray) MarshalJSON() ([]byte, error) {
	return json.Marshal(struct {
		ODataType string            `json:"@odata.type"`
		Data      intSliceFromBytes `json:"Data"`
	}{
		ODataType: "#Exchange.ByteArrayType",
		Data:      intSliceFromBytes(b.Data),
	})
}

func (b *ExchangeByteArray) UnmarshalJSON(data []byte) error {
	var arr []int
	if err := json.Unmarshal(data, &arr); err != nil {
		return fmt.Errorf("json.Unmarshal(): %w", err)
	}
	b.Data = make([]byte, len(arr))
	for i, v := range arr {
		if v < 0 || v > math.MaxUint8 {
			return fmt.Errorf("%d is not a byte", v)
		}
		b.Data[i] = byte(v)
	}
	return nil
}
