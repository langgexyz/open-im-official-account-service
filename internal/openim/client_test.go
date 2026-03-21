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
	// SendGroupMessage 现在接受预编码的 envelope 字符串
	msgID, err := client.SendGroupMessage(context.Background(), "0", `{"version":1,"type":1,"data":{"title":"test","cover_path":"","summary":"","content_path":"articles/x.html"}}`)
	if err != nil {
		t.Fatal(err)
	}
	if msgID == "" {
		t.Fatal("expected non-empty msgID")
	}
}
