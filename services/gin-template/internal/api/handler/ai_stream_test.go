package handler

import (
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"

	"aurvis.cn/crane-starter/gin-template/internal/api/middleware"
	"aurvis.cn/crane-starter/gin-template/internal/dto"
)

func TestChatStreamLifetime(t *testing.T) {
	for _, disconnect := range []bool{false, true} {
		t.Run(fmt.Sprintf("disconnect=%t", disconnect), func(t *testing.T) {
			done := make(chan struct{})
			upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				defer close(done)
				fmt.Fprint(w, "data: first\n\n")
				w.(http.Flusher).Flush()
				select {
				case <-r.Context().Done():
					return
				case <-time.After(1200 * time.Millisecond):
					fmt.Fprint(w, "data: last\n\n")
				}
			}))
			defer upstream.Close()
			t.Setenv("DEEPSEEK_BASE_URL", upstream.URL)
			t.Setenv("DEEPSEEK_API_KEY", "local-test")
			engine := gin.New()
			engine.POST("/", middleware.Validation(&dto.AIChatRequest{}), (&Handler{}).AIChat)
			proxy := httptest.NewUnstartedServer(engine)
			proxy.Config.WriteTimeout = 500 * time.Millisecond
			proxy.Start()
			defer proxy.Close()
			client := proxy.Client()
			client.Timeout = 5 * time.Second
			res, err := client.Post(proxy.URL, "application/json", strings.NewReader(`{"messages":[{"role":"user","content":"test"}]}`))
			require.NoError(t, err)
			defer res.Body.Close()
			require.Contains(t, res.Header.Get("Content-Type"), "text/event-stream")
			if disconnect {
				require.NoError(t, res.Body.Close())
				select {
				case <-done:
				case <-time.After(time.Second):
					t.Fatal("upstream not canceled")
				}
				return
			}
			body, err := io.ReadAll(res.Body)
			require.NoError(t, err)
			require.Equal(t, "data: first\n\ndata: last\n\n", string(body))
		})
	}
}
