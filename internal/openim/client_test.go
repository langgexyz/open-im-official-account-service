package openim_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/langgexyz/open-im-official-account-service/internal/openim"
)

func TestSendGroupMsg(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"errCode":0,"errMsg":"","data":{"serverMsgID":"msg123"}}`))
	}))
	defer srv.Close()

	client := openim.NewClient(srv.URL, "admin-token")
	msgID, err := client.SendGroupMessage(context.Background(), "0", map[string]any{
		"content_type": "article",
		"title":        "test",
	})
	if err != nil {
		t.Fatal(err)
	}
	if msgID == "" {
		t.Fatal("expected msg_id")
	}
}
