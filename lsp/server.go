package lsp

import (
	"context"
	"encoding/json"
	"io"
	"log"

	"gommet-ls/gommet"
)

type Server struct {
	expander *gommet.Expander
}

func NewServer() *Server {
	return &Server{
		expander: gommet.NewExpander(),
	}
}

func (s *Server) Run(ctx context.Context, in io.Reader, out io.Writer) error {
	conn := NewConn(in, out)
	
	for {
		msg, err := conn.ReadMessage()
		if err != nil {
			if err == io.EOF {
				return nil
			}
			return err
		}
		
		response := s.handleMessage(msg)
		if response != nil {
			if err := conn.WriteMessage(response); err != nil {
				return err
			}
		}
	}
}

func (s *Server) handleMessage(msg *Message) *Message {
	switch msg.Method {
	case "initialize":
		return s.handleInitialize(msg)
	case "initialized":
		return nil
	case "textDocument/didOpen":
		s.handleDidOpen(msg)
		return nil
	case "textDocument/didChange":
		s.handleDidChange(msg)
		return nil
	case "textDocument/completion":
		return s.handleCompletion(msg)
	case "textDocument/codeAction":
		return s.handleCodeAction(msg)
	case "shutdown":
		return &Message{ID: msg.ID, Result: NullResult}
	case "exit":
		return nil
	default:
		if msg.ID != nil {
			return &Message{ID: msg.ID, Result: NullResult}
		}
		return nil
	}
}

func (s *Server) handleInitialize(msg *Message) *Message {
	result := map[string]interface{}{
		"capabilities": map[string]interface{}{
			"completionProvider": map[string]interface{}{
				"triggerCharacters": []string{".", "#", ">", "+", "^", "*", "[", "]", "(", ")", "{", "}", "/", "|", ":", "$", "@", "!"},
			},
			"textDocumentSync": 1,
			"codeActionProvider": map[string]interface{}{
				"codeActionKinds": []string{"refactor.rewrite"},
			},
		},
	}
	
	return &Message{ID: msg.ID, Result: result}
}

func (s *Server) handleCompletion(msg *Message) *Message {
	var params CompletionParams
	if err := json.Unmarshal(msg.Params, &params); err != nil {
		log.Printf("failed to parse completion params: %v", err)
		return &Message{ID: msg.ID, Result: CompletionList{IsIncomplete: false, Items: []gommet.CompletionItem{}}}
	}
	
	pos := gommet.Position{
		Line:      params.Position.Line,
		Character: params.Position.Character,
	}
	
	items := s.expander.Complete(params.TextDocument.URI, pos, params.Context)
	
	return &Message{ID: msg.ID, Result: CompletionList{IsIncomplete: true, Items: items}}
}

type CompletionList struct {
	IsIncomplete bool                     `json:"isIncomplete"`
	Items        []gommet.CompletionItem `json:"items"`
}

type CompletionParams struct {
	TextDocument struct {
		URI string `json:"uri"`
	} `json:"textDocument"`
	Position Position `json:"position"`
	Context  struct {
		TriggerKind int `json:"triggerKind"`
	} `json:"context"`
}

type Position struct {
	Line      int `json:"line"`
	Character int `json:"character"`
}

func (s *Server) handleDidOpen(msg *Message) {
	var params struct {
		TextDocument struct {
			URI  string `json:"uri"`
			Text string `json:"text"`
		} `json:"textDocument"`
	}
	
	if err := json.Unmarshal(msg.Params, &params); err != nil {
		log.Printf("failed to parse didOpen params: %v", err)
		return
	}
	
	s.expander.UpdateDocument(params.TextDocument.URI, params.TextDocument.Text)
}

func (s *Server) handleDidChange(msg *Message) {
	var params struct {
		TextDocument struct {
			URI string `json:"uri"`
		} `json:"textDocument"`
		ContentChanges []struct {
			Text string `json:"text"`
		} `json:"contentChanges"`
	}
	
	if err := json.Unmarshal(msg.Params, &params); err != nil {
		log.Printf("failed to parse didChange params: %v", err)
		return
	}
	
	if len(params.ContentChanges) > 0 {
		s.expander.UpdateDocument(params.TextDocument.URI, params.ContentChanges[0].Text)
	}
}
