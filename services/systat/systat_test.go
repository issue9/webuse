// SPDX-FileCopyrightText: 2025-2026 caixw
//
// SPDX-License-Identifier: MIT

package systat

import (
	"bytes"
	"os"
	"testing"
	"time"

	"github.com/issue9/assert/v6"
	"github.com/issue9/events"
	"github.com/issue9/logs/v8"
	"github.com/issue9/logs/v8/handlers"
	"github.com/issue9/web"
	"github.com/issue9/web/negotiation"
	"github.com/issue9/web/negotiation/codecs"
	"github.com/issue9/web/negotiation/codecs/sse"
	"github.com/issue9/web/server"
	"github.com/issue9/web/startuptest"
	"golang.org/x/text/language"
)

var _ events.Subscriber[*Stats] = &service{}

func TestSystat(t *testing.T) {
	a := assert.New(t, false)
	ts := startuptest.NewTestServerStartup(a)
	mt := codecs.NewMediaType(codecs.NewNOP(), sse.Mimetype, "", "", negotiation.PatchKindNone)
	s, err := server.NewHTTP("test", "1.0.0", &server.Options{
		Startup:     ts,
		Negotiation: negotiation.New[*web.Context](language.SimplifiedChinese, nil).AddMediaType(mt),
		Logs:        logs.New(handlers.NewTerm(os.Stderr, nil, ""), logs.WithLevels(logs.AllLevels()...)),
	})
	a.NotError(err).NotNil(s)

	defer s.Close(0)

	sub := Init(s, time.Second, 10)
	o1 := &bytes.Buffer{}
	o2 := &bytes.Buffer{}

	sub.Subscribe(func(data *Stats) {
		o1.Write([]byte(data.Created.String()))
	})
	time.Sleep(2 * time.Second)
	a.NotZero(o1.Len()).
		Zero(o2.Len())

	// 后订阅，但是内容应该和之前 o1 是一样的

	sub.Subscribe(func(data *Stats) {
		o2.Write([]byte(data.Created.String()))
	})

	a.NotZero(o1.Len()).
		NotZero(o2.Len()).
		Equal(o1.String(), o2.String())
}
