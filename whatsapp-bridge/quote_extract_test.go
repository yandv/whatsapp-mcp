package main

import (
	"testing"

	waProto "go.mau.fi/whatsmeow/binary/proto"
	"google.golang.org/protobuf/proto"
)

func TestExtractQuote(t *testing.T) {
	ctx := &waProto.ContextInfo{StanzaID: proto.String("Q1"), Participant: proto.String("5511999@s.whatsapp.net")}
	cases := map[string]*waProto.Message{
		"text":     {ExtendedTextMessage: &waProto.ExtendedTextMessage{ContextInfo: ctx}},
		"image":    {ImageMessage: &waProto.ImageMessage{ContextInfo: ctx}},
		"audio":    {AudioMessage: &waProto.AudioMessage{ContextInfo: ctx}},
		"video":    {VideoMessage: &waProto.VideoMessage{ContextInfo: ctx}},
		"document": {DocumentMessage: &waProto.DocumentMessage{ContextInfo: ctx}},
		"sticker":  {StickerMessage: &waProto.StickerMessage{ContextInfo: ctx}},
	}
	for name, msg := range cases {
		id, sender := extractQuote(msg)
		if id != "Q1" || sender != "5511999" {
			t.Errorf("%s: got %q %q", name, id, sender)
		}
	}
	if id, sender := extractQuote(&waProto.Message{Conversation: proto.String("x")}); id != "" || sender != "" {
		t.Errorf("plain: got %q %q", id, sender)
	}
	if id, _ := extractQuote(nil); id != "" {
		t.Errorf("nil: got %q", id)
	}
}
