package main

import (
	"testing"

	waProto "go.mau.fi/whatsmeow/binary/proto"
	"google.golang.org/protobuf/proto"
)

func TestExtractTextContent(t *testing.T) {
	cases := map[string]struct {
		msg  *waProto.Message
		want string
	}{
		"plain text":            {&waProto.Message{Conversation: proto.String("hi")}, "hi"},
		"extended text":         {&waProto.Message{ExtendedTextMessage: &waProto.ExtendedTextMessage{Text: proto.String("a reply")}}, "a reply"},
		"image caption":         {&waProto.Message{ImageMessage: &waProto.ImageMessage{Caption: proto.String("fix this button")}}, "fix this button"},
		"video caption":         {&waProto.Message{VideoMessage: &waProto.VideoMessage{Caption: proto.String("watch this")}}, "watch this"},
		"document caption":      {&waProto.Message{DocumentMessage: &waProto.DocumentMessage{Caption: proto.String("the contract")}}, "the contract"},
		"image without caption": {&waProto.Message{ImageMessage: &waProto.ImageMessage{}}, ""},
		"audio":                 {&waProto.Message{AudioMessage: &waProto.AudioMessage{}}, ""},
		"no message":            {nil, ""},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			if got := extractTextContent(tc.msg); got != tc.want {
				t.Errorf("got %q, want %q", got, tc.want)
			}
		})
	}
}
