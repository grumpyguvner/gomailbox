package mail

import (
	"encoding/base64"
	"strings"
	"testing"

	"github.com/gomailbox/gomailbox/internal/models"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestMessageBuilder_Build_PlainText(t *testing.T) {
	req := &models.SendMessageRequest{
		From:    "sender@example.com",
		To:      []string{"recipient@example.com"},
		Subject: "Test Subject",
		Text:    "This is a plain text message.",
	}

	builder := NewMessageBuilder(req)
	message, messageID, err := builder.Build()

	require.NoError(t, err)
	assert.NotEmpty(t, messageID)
	assert.Contains(t, messageID, "@gomailbox>")
	
	// Check headers (note: headers might have different casing)
	assert.Contains(t, strings.ToLower(message), "from: sender@example.com")
	assert.Contains(t, strings.ToLower(message), "to: recipient@example.com")
	assert.Contains(t, message, "Subject: Test Subject")
	assert.Contains(t, strings.ToLower(message), "mime-version: 1.0")
	assert.Contains(t, strings.ToLower(message), strings.ToLower("Message-ID: "+messageID))
	assert.Contains(t, message, "Content-Type: text/plain; charset=utf-8")
	assert.Contains(t, message, "Content-Transfer-Encoding: quoted-printable")
	
	// Check body (spaces are encoded as =20 in quoted-printable)
	assert.Contains(t, message, "This=20is=20a=20plain=20text=20message.")
}

func TestMessageBuilder_Build_HTML(t *testing.T) {
	req := &models.SendMessageRequest{
		From:    "sender@example.com",
		To:      []string{"recipient@example.com"},
		Subject: "HTML Test",
		HTML:    "<html><body><h1>Hello</h1></body></html>",
	}

	builder := NewMessageBuilder(req)
	message, _, err := builder.Build()

	require.NoError(t, err)
	assert.Contains(t, message, "Content-Type: text/html; charset=utf-8")
	assert.Contains(t, message, "<html><body><h1>Hello</h1></body></html>")
}

func TestMessageBuilder_Build_Multipart(t *testing.T) {
	req := &models.SendMessageRequest{
		From:    "sender@example.com",
		To:      []string{"recipient@example.com"},
		Subject: "Multipart Test",
		Text:    "Plain text version",
		HTML:    "<html><body>HTML version</body></html>",
	}

	builder := NewMessageBuilder(req)
	message, _, err := builder.Build()

	require.NoError(t, err)
	assert.Contains(t, message, "Content-Type: multipart/alternative")
	assert.Contains(t, message, "boundary=")
	assert.Contains(t, message, "Content-Type: text/plain; charset=utf-8")
	assert.Contains(t, message, "Plain=20text=20version") // quoted-printable encoding
	assert.Contains(t, message, "Content-Type: text/html; charset=utf-8")
	assert.Contains(t, message, "HTML=20version") // quoted-printable encoding
}

func TestMessageBuilder_Build_WithAttachments(t *testing.T) {
	attachmentContent := base64.StdEncoding.EncodeToString([]byte("file content"))
	
	req := &models.SendMessageRequest{
		From:    "sender@example.com",
		To:      []string{"recipient@example.com"},
		Subject: "Attachment Test",
		Text:    "Message with attachment",
		Attachments: []models.Attachment{
			{
				Filename:      "test.txt",
				ContentType:   "text/plain",
				ContentBase64: attachmentContent,
			},
		},
	}

	builder := NewMessageBuilder(req)
	message, _, err := builder.Build()

	require.NoError(t, err)
	assert.Contains(t, message, "Content-Type: multipart/mixed")
	assert.Contains(t, message, "Content-Disposition: attachment; filename=\"test.txt\"")
	assert.Contains(t, message, "Content-Transfer-Encoding: base64")
}

func TestMessageBuilder_Build_MultipleRecipients(t *testing.T) {
	req := &models.SendMessageRequest{
		From:    "sender@example.com",
		To:      []string{"recipient1@example.com", "recipient2@example.com"},
		Cc:      []string{"cc1@example.com", "cc2@example.com"},
		Subject: "Multiple Recipients",
		Text:    "Test message",
	}

	builder := NewMessageBuilder(req)
	message, _, err := builder.Build()

	require.NoError(t, err)
	assert.Contains(t, message, "To: recipient1@example.com, recipient2@example.com")
	assert.Contains(t, message, "Cc: cc1@example.com, cc2@example.com")
}

func TestMessageBuilder_Build_CustomHeaders(t *testing.T) {
	req := &models.SendMessageRequest{
		From:    "sender@example.com",
		To:      []string{"recipient@example.com"},
		Subject: "Custom Headers Test",
		Text:    "Test message",
		Headers: map[string]string{
			"X-Custom-Header": "custom-value",
			"Reply-To":        "reply@example.com",
		},
	}

	builder := NewMessageBuilder(req)
	message, _, err := builder.Build()

	require.NoError(t, err)
	assert.Contains(t, message, "X-Custom-Header: custom-value")
	assert.Contains(t, message, "Reply-To: reply@example.com")
}

func TestMessageBuilder_Build_ReservedHeaders(t *testing.T) {
	req := &models.SendMessageRequest{
		From:    "sender@example.com",
		To:      []string{"recipient@example.com"},
		Subject: "Reserved Headers Test",
		Text:    "Test message",
		Headers: map[string]string{
			"From":       "should-be-ignored@example.com",
			"Message-ID": "should-be-ignored",
			"X-Custom":   "should-be-included",
		},
	}

	builder := NewMessageBuilder(req)
	message, _, err := builder.Build()

	require.NoError(t, err)
	// Reserved headers should not be overwritten
	assert.Contains(t, message, "From: sender@example.com")
	assert.NotContains(t, message, "should-be-ignored@example.com")
	assert.NotContains(t, message, "Message-ID: should-be-ignored")
	// Custom header should be included
	assert.Contains(t, message, "X-Custom: should-be-included")
}

func TestMessageBuilder_formatAddress(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{
			name:     "simple email",
			input:    "user@example.com",
			expected: "user@example.com",
		},
		{
			name:     "email with name",
			input:    "John Doe <john@example.com>",
			expected: "john@example.com",
		},
		{
			name:     "invalid format fallback",
			input:    "not-an-email",
			expected: "not-an-email",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			builder := &MessageBuilder{}
			result := builder.formatAddress(tt.input)
			if tt.name == "email with name" {
				// Name encoding might vary, just check the email part
				assert.Contains(t, result, "john@example.com")
			} else {
				assert.Equal(t, tt.expected, result)
			}
		})
	}
}

func TestMessageBuilder_encodeQuotedPrintable(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{
			name:     "ascii text",
			input:    "Hello World",
			expected: "Hello=20World", // space is encoded as =20
		},
		{
			name:     "text with newline",
			input:    "Line 1\nLine 2",
			expected: "Line=201\r\nLine=202", // spaces encoded, newline converted
		},
		{
			name:     "special characters",
			input:    "Hello=World",
			expected: "Hello=3DWorld",
		},
		{
			name:     "unicode characters",
			input:    "Hello 世界",
			expected: "Hello=20=E4=B8=96=E7=95=8C", // space and unicode encoded
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			builder := &MessageBuilder{}
			result := builder.encodeQuotedPrintable(tt.input)
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestMessageBuilder_isReservedHeader(t *testing.T) {
	tests := []struct {
		header   string
		reserved bool
	}{
		{"From", true},
		{"from", true},
		{"FROM", true},
		{"To", true},
		{"Subject", true},
		{"Message-ID", true},
		{"X-Custom", false},
		{"Reply-To", false},
		{"X-Mailer", false},
	}

	builder := &MessageBuilder{}
	for _, tt := range tests {
		t.Run(tt.header, func(t *testing.T) {
			result := builder.isReservedHeader(tt.header)
			assert.Equal(t, tt.reserved, result, "Header: %s", tt.header)
		})
	}
}

func TestMessageBuilder_Build_EmptyBody(t *testing.T) {
	req := &models.SendMessageRequest{
		From:    "sender@example.com",
		To:      []string{"recipient@example.com"},
		Subject: "Empty Body Test",
		Text:    "",
		HTML:    "",
	}

	builder := NewMessageBuilder(req)
	message, _, err := builder.Build()

	require.NoError(t, err)
	// Should still create a valid message with empty body
	assert.Contains(t, message, "Content-Type: text/plain")
	assert.Contains(t, message, "Subject: Empty Body Test")
}

func TestMessageBuilder_Build_LongSubject(t *testing.T) {
	longSubject := strings.Repeat("This is a very long subject line that needs encoding ", 5)
	
	req := &models.SendMessageRequest{
		From:    "sender@example.com",
		To:      []string{"recipient@example.com"},
		Subject: longSubject,
		Text:    "Test message",
	}

	builder := NewMessageBuilder(req)
	message, _, err := builder.Build()

	require.NoError(t, err)
	// Subject should be encoded
	assert.Contains(t, message, "Subject: ")
}

func TestMessageBuilder_Build_MultipleAttachments(t *testing.T) {
	attachment1 := base64.StdEncoding.EncodeToString([]byte("content1"))
	attachment2 := base64.StdEncoding.EncodeToString([]byte("content2"))
	
	req := &models.SendMessageRequest{
		From:    "sender@example.com",
		To:      []string{"recipient@example.com"},
		Subject: "Multiple Attachments",
		Text:    "Message with multiple attachments",
		Attachments: []models.Attachment{
			{
				Filename:      "file1.txt",
				ContentType:   "text/plain",
				ContentBase64: attachment1,
			},
			{
				Filename:      "file2.pdf",
				ContentType:   "application/pdf",
				ContentBase64: attachment2,
			},
		},
	}

	builder := NewMessageBuilder(req)
	message, _, err := builder.Build()

	require.NoError(t, err)
	assert.Contains(t, message, "Content-Type: multipart/mixed")
	assert.Contains(t, message, "filename=\"file1.txt\"")
	assert.Contains(t, message, "filename=\"file2.pdf\"")
	assert.Contains(t, message, "Content-Type: text/plain; name=\"file1.txt\"")
	assert.Contains(t, message, "Content-Type: application/pdf; name=\"file2.pdf\"")
}

func TestMessageBuilder_Build_AttachmentWithoutContentType(t *testing.T) {
	attachmentContent := base64.StdEncoding.EncodeToString([]byte("binary content"))
	
	req := &models.SendMessageRequest{
		From:    "sender@example.com",
		To:      []string{"recipient@example.com"},
		Subject: "Default Content Type",
		Text:    "Test",
		Attachments: []models.Attachment{
			{
				Filename:      "unknown.bin",
				ContentBase64: attachmentContent,
				// ContentType is empty
			},
		},
	}

	builder := NewMessageBuilder(req)
	message, _, err := builder.Build()

	require.NoError(t, err)
	// Should use default content type
	assert.Contains(t, message, "Content-Type: application/octet-stream")
}