package api_test

import (
	"encoding/json"
	"testing"
	"time"
)

// QuoteData represents a real-time quote
type QuoteData struct {
	Symbol    string    `json:"symbol"`
	Bid       float64   `json:"bid"`
	Ask       float64   `json:"ask"`
	Last      float64   `json:"last"`
	Volume    int64     `json:"volume"`
	Timestamp time.Time `json:"timestamp"`
}

// TradeData represents a trade event
type TradeData struct {
	Symbol    string    `json:"symbol"`
	Price     float64   `json:"price"`
	Size      int       `json:"size"`
	Side      string    `json:"side"`
	TradeID   string    `json:"trade_id"`
	Timestamp time.Time `json:"timestamp"`
}

// OrderBookLevel represents a single order book level
type OrderBookLevel struct {
	Price float64 `json:"price"`
	Size  int     `json:"size"`
}

// OrderBookData represents order book data
type OrderBookData struct {
	Symbol    string           `json:"symbol"`
	Bids      []OrderBookLevel `json:"bids"`
	Asks      []OrderBookLevel `json:"asks"`
	Timestamp time.Time        `json:"timestamp"`
}

// ErrorData represents error information
type ErrorData struct {
	Code    string `json:"code"`
	Message string `json:"message"`
	Details string `json:"details,omitempty"`
}

// MessageSerializer handles WebSocket message serialization
type MessageSerializer struct{}

// NewMessageSerializer creates a new message serializer
func NewMessageSerializer() *MessageSerializer {
	return &MessageSerializer{}
}

// SerializeQuote serializes quote data
func (s *MessageSerializer) SerializeQuote(quote *QuoteData) ([]byte, error) {
	msg := WSMessage{
		Type:      WSData,
		Channel:   "quotes",
		Symbols:   []string{quote.Symbol},
		Data:      quote,
		Timestamp: time.Now(),
	}
	return json.Marshal(msg)
}

// DeserializeQuote deserializes quote data from a message
func (s *MessageSerializer) DeserializeQuote(data []byte) (*QuoteData, error) {
	var msg WSMessage
	if err := json.Unmarshal(data, &msg); err != nil {
		return nil, err
	}

	// Convert data to QuoteData
	dataBytes, err := json.Marshal(msg.Data)
	if err != nil {
		return nil, err
	}

	var quote QuoteData
	if err := json.Unmarshal(dataBytes, &quote); err != nil {
		return nil, err
	}

	return &quote, nil
}

// SerializeTrade serializes trade data
func (s *MessageSerializer) SerializeTrade(trade *TradeData) ([]byte, error) {
	msg := WSMessage{
		Type:      WSData,
		Channel:   "trades",
		Symbols:   []string{trade.Symbol},
		Data:      trade,
		Timestamp: time.Now(),
	}
	return json.Marshal(msg)
}

// DeserializeTrade deserializes trade data from a message
func (s *MessageSerializer) DeserializeTrade(data []byte) (*TradeData, error) {
	var msg WSMessage
	if err := json.Unmarshal(data, &msg); err != nil {
		return nil, err
	}

	dataBytes, err := json.Marshal(msg.Data)
	if err != nil {
		return nil, err
	}

	var trade TradeData
	if err := json.Unmarshal(dataBytes, &trade); err != nil {
		return nil, err
	}

	return &trade, nil
}

// SerializeOrderBook serializes order book data
func (s *MessageSerializer) SerializeOrderBook(book *OrderBookData) ([]byte, error) {
	msg := WSMessage{
		Type:      WSData,
		Channel:   "orderbook",
		Symbols:   []string{book.Symbol},
		Data:      book,
		Timestamp: time.Now(),
	}
	return json.Marshal(msg)
}

// DeserializeOrderBook deserializes order book data from a message
func (s *MessageSerializer) DeserializeOrderBook(data []byte) (*OrderBookData, error) {
	var msg WSMessage
	if err := json.Unmarshal(data, &msg); err != nil {
		return nil, err
	}

	dataBytes, err := json.Marshal(msg.Data)
	if err != nil {
		return nil, err
	}

	var book OrderBookData
	if err := json.Unmarshal(dataBytes, &book); err != nil {
		return nil, err
	}

	return &book, nil
}

// SerializeError serializes error data
func (s *MessageSerializer) SerializeError(errData *ErrorData) ([]byte, error) {
	msg := WSMessage{
		Type:      WSErrorMsg,
		Error:     errData.Message,
		Timestamp: time.Now(),
		Meta: map[string]interface{}{
			"code":    errData.Code,
			"details": errData.Details,
		},
	}
	return json.Marshal(msg)
}

// TestSerializeQuoteData tests quote data serialization
func TestSerializeQuoteData(t *testing.T) {
	serializer := NewMessageSerializer()

	quote := &QuoteData{
		Symbol:    "AAPL",
		Bid:       150.00,
		Ask:       150.05,
		Last:      150.02,
		Volume:    1000000,
		Timestamp: time.Now(),
	}

	data, err := serializer.SerializeQuote(quote)
	if err != nil {
		t.Fatalf("failed to serialize quote: %v", err)
	}

	if len(data) == 0 {
		t.Error("expected non-empty serialized data")
	}

	// Verify JSON structure
	var msg map[string]interface{}
	if err := json.Unmarshal(data, &msg); err != nil {
		t.Fatalf("serialized data is not valid JSON: %v", err)
	}

	if msg["type"] != string(WSData) {
		t.Errorf("expected type %s, got %v", WSData, msg["type"])
	}

	if msg["channel"] != "quotes" {
		t.Errorf("expected channel 'quotes', got %v", msg["channel"])
	}
}

// TestDeserializeQuoteData tests quote data deserialization
func TestDeserializeQuoteData(t *testing.T) {
	serializer := NewMessageSerializer()

	original := &QuoteData{
		Symbol:    "GOOGL",
		Bid:       140.50,
		Ask:       140.55,
		Last:      140.52,
		Volume:    500000,
		Timestamp: time.Now().Truncate(time.Millisecond),
	}

	data, err := serializer.SerializeQuote(original)
	if err != nil {
		t.Fatalf("failed to serialize: %v", err)
	}

	deserialized, err := serializer.DeserializeQuote(data)
	if err != nil {
		t.Fatalf("failed to deserialize: %v", err)
	}

	if deserialized.Symbol != original.Symbol {
		t.Errorf("expected symbol %s, got %s", original.Symbol, deserialized.Symbol)
	}

	if deserialized.Bid != original.Bid {
		t.Errorf("expected bid %f, got %f", original.Bid, deserialized.Bid)
	}

	if deserialized.Ask != original.Ask {
		t.Errorf("expected ask %f, got %f", original.Ask, deserialized.Ask)
	}

	if deserialized.Volume != original.Volume {
		t.Errorf("expected volume %d, got %d", original.Volume, deserialized.Volume)
	}
}

// TestSerializeTradeData tests trade data serialization
func TestSerializeTradeData(t *testing.T) {
	serializer := NewMessageSerializer()

	trade := &TradeData{
		Symbol:    "TSLA",
		Price:     250.00,
		Size:      100,
		Side:      "buy",
		TradeID:   "trade-123",
		Timestamp: time.Now(),
	}

	data, err := serializer.SerializeTrade(trade)
	if err != nil {
		t.Fatalf("failed to serialize trade: %v", err)
	}

	deserialized, err := serializer.DeserializeTrade(data)
	if err != nil {
		t.Fatalf("failed to deserialize trade: %v", err)
	}

	if deserialized.Symbol != trade.Symbol {
		t.Errorf("expected symbol %s, got %s", trade.Symbol, deserialized.Symbol)
	}

	if deserialized.Price != trade.Price {
		t.Errorf("expected price %f, got %f", trade.Price, deserialized.Price)
	}

	if deserialized.Size != trade.Size {
		t.Errorf("expected size %d, got %d", trade.Size, deserialized.Size)
	}

	if deserialized.Side != trade.Side {
		t.Errorf("expected side %s, got %s", trade.Side, deserialized.Side)
	}

	if deserialized.TradeID != trade.TradeID {
		t.Errorf("expected trade ID %s, got %s", trade.TradeID, deserialized.TradeID)
	}
}

// TestSerializeOrderBookData tests order book data serialization
func TestSerializeOrderBookData(t *testing.T) {
	serializer := NewMessageSerializer()

	book := &OrderBookData{
		Symbol: "MSFT",
		Bids: []OrderBookLevel{
			{Price: 350.00, Size: 100},
			{Price: 349.99, Size: 200},
			{Price: 349.98, Size: 150},
		},
		Asks: []OrderBookLevel{
			{Price: 350.01, Size: 100},
			{Price: 350.02, Size: 250},
			{Price: 350.03, Size: 175},
		},
		Timestamp: time.Now(),
	}

	data, err := serializer.SerializeOrderBook(book)
	if err != nil {
		t.Fatalf("failed to serialize order book: %v", err)
	}

	deserialized, err := serializer.DeserializeOrderBook(data)
	if err != nil {
		t.Fatalf("failed to deserialize order book: %v", err)
	}

	if deserialized.Symbol != book.Symbol {
		t.Errorf("expected symbol %s, got %s", book.Symbol, deserialized.Symbol)
	}

	if len(deserialized.Bids) != len(book.Bids) {
		t.Errorf("expected %d bids, got %d", len(book.Bids), len(deserialized.Bids))
	}

	if len(deserialized.Asks) != len(book.Asks) {
		t.Errorf("expected %d asks, got %d", len(book.Asks), len(deserialized.Asks))
	}
}

// TestSerializeErrorData tests error data serialization
func TestSerializeErrorData(t *testing.T) {
	serializer := NewMessageSerializer()

	errData := &ErrorData{
		Code:    "INVALID_SYMBOL",
		Message: "Symbol not found",
		Details: "The requested symbol 'XYZ' is not available",
	}

	data, err := serializer.SerializeError(errData)
	if err != nil {
		t.Fatalf("failed to serialize error: %v", err)
	}

	var msg WSMessage
	if err := json.Unmarshal(data, &msg); err != nil {
		t.Fatalf("failed to unmarshal: %v", err)
	}

	if msg.Type != WSErrorMsg {
		t.Errorf("expected type %s, got %s", WSErrorMsg, msg.Type)
	}

	if msg.Error != errData.Message {
		t.Errorf("expected error message '%s', got '%s'", errData.Message, msg.Error)
	}
}

// TestMessageWithMissingFields tests deserialization with missing fields
func TestMessageWithMissingFields(t *testing.T) {
	serializer := NewMessageSerializer()

	// JSON with missing optional fields
	data := []byte(`{
		"type": "data",
		"channel": "quotes",
		"symbols": ["AAPL"],
		"data": {
			"symbol": "AAPL",
			"bid": 150.00,
			"ask": 150.05
		},
		"timestamp": "2024-01-15T10:30:00Z"
	}`)

	quote, err := serializer.DeserializeQuote(data)
	if err != nil {
		t.Fatalf("failed to deserialize with missing fields: %v", err)
	}

	if quote.Symbol != "AAPL" {
		t.Errorf("expected symbol AAPL, got %s", quote.Symbol)
	}

	// Missing fields should be zero values
	if quote.Last != 0 {
		t.Errorf("expected last to be 0, got %f", quote.Last)
	}

	if quote.Volume != 0 {
		t.Errorf("expected volume to be 0, got %d", quote.Volume)
	}
}

// TestInvalidJSONDeserialization tests deserialization of invalid JSON
func TestInvalidJSONDeserialization(t *testing.T) {
	serializer := NewMessageSerializer()

	invalidData := []byte(`not valid json`)

	_, err := serializer.DeserializeQuote(invalidData)
	if err == nil {
		t.Error("expected error for invalid JSON")
	}
}

// TestEmptyMessageDeserialization tests deserialization of empty message
func TestEmptyMessageDeserialization(t *testing.T) {
	serializer := NewMessageSerializer()

	emptyData := []byte(`{}`)

	quote, err := serializer.DeserializeQuote(emptyData)
	if err != nil {
		t.Fatalf("failed to deserialize empty message: %v", err)
	}

	// All fields should be zero values
	if quote.Symbol != "" {
		t.Errorf("expected empty symbol, got %s", quote.Symbol)
	}
}

// TestLargeOrderBookSerialization tests serialization of large order book
func TestLargeOrderBookSerialization(t *testing.T) {
	serializer := NewMessageSerializer()

	// Create large order book with 100 levels
	book := &OrderBookData{
		Symbol:    "NVDA",
		Bids:      make([]OrderBookLevel, 100),
		Asks:      make([]OrderBookLevel, 100),
		Timestamp: time.Now(),
	}

	for i := 0; i < 100; i++ {
		book.Bids[i] = OrderBookLevel{Price: 500.00 - float64(i)*0.01, Size: 100 + i}
		book.Asks[i] = OrderBookLevel{Price: 500.01 + float64(i)*0.01, Size: 100 + i}
	}

	data, err := serializer.SerializeOrderBook(book)
	if err != nil {
		t.Fatalf("failed to serialize large order book: %v", err)
	}

	deserialized, err := serializer.DeserializeOrderBook(data)
	if err != nil {
		t.Fatalf("failed to deserialize large order book: %v", err)
	}

	if len(deserialized.Bids) != 100 {
		t.Errorf("expected 100 bids, got %d", len(deserialized.Bids))
	}

	if len(deserialized.Asks) != 100 {
		t.Errorf("expected 100 asks, got %d", len(deserialized.Asks))
	}
}

// TestPrecisionInSerialization tests that price precision is maintained
func TestPrecisionInSerialization(t *testing.T) {
	serializer := NewMessageSerializer()

	quote := &QuoteData{
		Symbol:    "BTC",
		Bid:       45123.456789,
		Ask:       45123.567891,
		Last:      45123.512345,
		Volume:    1000,
		Timestamp: time.Now(),
	}

	data, err := serializer.SerializeQuote(quote)
	if err != nil {
		t.Fatalf("failed to serialize: %v", err)
	}

	deserialized, err := serializer.DeserializeQuote(data)
	if err != nil {
		t.Fatalf("failed to deserialize: %v", err)
	}

	// Check precision is maintained (within float64 limits)
	if deserialized.Bid != quote.Bid {
		t.Errorf("bid precision lost: expected %f, got %f", quote.Bid, deserialized.Bid)
	}

	if deserialized.Ask != quote.Ask {
		t.Errorf("ask precision lost: expected %f, got %f", quote.Ask, deserialized.Ask)
	}
}

// TestTimestampSerialization tests that timestamps are correctly serialized
func TestTimestampSerialization(t *testing.T) {
	serializer := NewMessageSerializer()

	now := time.Now().Truncate(time.Millisecond)

	quote := &QuoteData{
		Symbol:    "AAPL",
		Bid:       150.00,
		Ask:       150.05,
		Timestamp: now,
	}

	data, err := serializer.SerializeQuote(quote)
	if err != nil {
		t.Fatalf("failed to serialize: %v", err)
	}

	deserialized, err := serializer.DeserializeQuote(data)
	if err != nil {
		t.Fatalf("failed to deserialize: %v", err)
	}

	// Compare timestamps (allowing for timezone differences)
	if !deserialized.Timestamp.Equal(now) && deserialized.Timestamp.Unix() != now.Unix() {
		t.Errorf("timestamp mismatch: expected %v, got %v", now, deserialized.Timestamp)
	}
}

// TestMessageTypeIdentification tests correct message type identification
func TestMessageTypeIdentification(t *testing.T) {
	testCases := []struct {
		name     string
		msgType  WSMessageType
		expected string
	}{
		{"subscribe", WSSubscribe, "subscribe"},
		{"unsubscribe", WSUnsubscribe, "unsubscribe"},
		{"data", WSData, "data"},
		{"error", WSErrorMsg, "error"},
		{"ack", WSAck, "ack"},
		{"heartbeat", WSHeartbeat, "heartbeat"},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			msg := WSMessage{Type: tc.msgType}
			data, _ := json.Marshal(msg)

			var decoded map[string]interface{}
			json.Unmarshal(data, &decoded)

			if decoded["type"] != tc.expected {
				t.Errorf("expected type %s, got %v", tc.expected, decoded["type"])
			}
		})
	}
}

// TestBatchMessageSerialization tests serialization of batch messages
func TestBatchMessageSerialization(t *testing.T) {
	quotes := []*QuoteData{
		{Symbol: "AAPL", Bid: 150.00, Ask: 150.05},
		{Symbol: "GOOGL", Bid: 140.50, Ask: 140.55},
		{Symbol: "MSFT", Bid: 350.00, Ask: 350.05},
	}

	msg := WSMessage{
		Type:      WSData,
		Channel:   "quotes",
		Symbols:   []string{"AAPL", "GOOGL", "MSFT"},
		Data:      quotes,
		Timestamp: time.Now(),
	}

	data, err := json.Marshal(msg)
	if err != nil {
		t.Fatalf("failed to serialize batch: %v", err)
	}

	var decoded WSMessage
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("failed to deserialize batch: %v", err)
	}

	if len(decoded.Symbols) != 3 {
		t.Errorf("expected 3 symbols, got %d", len(decoded.Symbols))
	}
}
