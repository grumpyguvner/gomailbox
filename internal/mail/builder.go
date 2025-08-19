package mail

import (
	"bytes"
	"encoding/base64"
	"fmt"
	"mime"
	"mime/multipart"
	"net/mail"
	"net/textproto"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/gomailbox/gomailbox/internal/models"
)

type MessageBuilder struct {
	request *models.SendMessageRequest
}

func NewMessageBuilder(request *models.SendMessageRequest) *MessageBuilder {
	return &MessageBuilder{request: request}
}

func (mb *MessageBuilder) Build() (string, string, error) {
	var buffer bytes.Buffer
	messageID := fmt.Sprintf("<%s@gomailbox>", uuid.New().String())
	
	// Write headers
	headers := textproto.MIMEHeader{}
	headers.Set("From", mb.formatAddress(mb.request.From))
	headers.Set("To", mb.formatAddresses(mb.request.To))
	if len(mb.request.Cc) > 0 {
		headers.Set("Cc", mb.formatAddresses(mb.request.Cc))
	}
	headers.Set("Subject", mime.QEncoding.Encode("utf-8", mb.request.Subject))
	headers.Set("Date", time.Now().Format(time.RFC1123Z))
	headers.Set("Message-ID", messageID)
	headers.Set("MIME-Version", "1.0")
	
	// Add custom headers
	for k, v := range mb.request.Headers {
		if !mb.isReservedHeader(k) {
			headers.Set(k, v)
		}
	}
	
	// Write headers to buffer
	for k, vs := range headers {
		for _, v := range vs {
			fmt.Fprintf(&buffer, "%s: %s\r\n", k, v)
		}
	}
	
	// Handle body based on content type
	if len(mb.request.Attachments) > 0 {
		// Multipart/mixed for attachments
		boundary := mb.generateBoundary()
		fmt.Fprintf(&buffer, "Content-Type: multipart/mixed; boundary=\"%s\"\r\n", boundary)
		fmt.Fprintf(&buffer, "\r\n")
		
		// Create multipart writer
		writer := multipart.NewWriter(&buffer)
		writer.SetBoundary(boundary)
		
		// Add body part (text/html alternative)
		if mb.request.Text != "" || mb.request.HTML != "" {
			var altBuffer bytes.Buffer
			mb.writeAlternative(&altBuffer, "alt-"+boundary)
			
			bodyPart, _ := writer.CreatePart(textproto.MIMEHeader{
				"Content-Type": []string{"multipart/alternative; boundary=\"alt-" + boundary + "\""},
			})
			bodyPart.Write(altBuffer.Bytes())
		}
		
		// Add attachments
		for _, attachment := range mb.request.Attachments {
			mb.writeAttachment(writer, attachment)
		}
		
		writer.Close()
		
	} else if mb.request.HTML != "" && mb.request.Text != "" {
		// Multipart/alternative for text and HTML
		boundary := mb.generateBoundary()
		fmt.Fprintf(&buffer, "Content-Type: multipart/alternative; boundary=\"%s\"\r\n", boundary)
		fmt.Fprintf(&buffer, "\r\n")
		mb.writeAlternative(&buffer, boundary)
		
	} else if mb.request.HTML != "" {
		// HTML only
		fmt.Fprintf(&buffer, "Content-Type: text/html; charset=utf-8\r\n")
		fmt.Fprintf(&buffer, "Content-Transfer-Encoding: quoted-printable\r\n")
		fmt.Fprintf(&buffer, "\r\n")
		fmt.Fprintf(&buffer, "%s", mb.encodeQuotedPrintable(mb.request.HTML))
		
	} else {
		// Plain text only
		fmt.Fprintf(&buffer, "Content-Type: text/plain; charset=utf-8\r\n")
		fmt.Fprintf(&buffer, "Content-Transfer-Encoding: quoted-printable\r\n")
		fmt.Fprintf(&buffer, "\r\n")
		fmt.Fprintf(&buffer, "%s", mb.encodeQuotedPrintable(mb.request.Text))
	}
	
	return buffer.String(), messageID, nil
}

func (mb *MessageBuilder) writeAlternative(writer *bytes.Buffer, boundary string) {
	// Text part
	if mb.request.Text != "" {
		fmt.Fprintf(writer, "--%s\r\n", boundary)
		fmt.Fprintf(writer, "Content-Type: text/plain; charset=utf-8\r\n")
		fmt.Fprintf(writer, "Content-Transfer-Encoding: quoted-printable\r\n")
		fmt.Fprintf(writer, "\r\n")
		fmt.Fprintf(writer, "%s\r\n", mb.encodeQuotedPrintable(mb.request.Text))
	}
	
	// HTML part
	if mb.request.HTML != "" {
		fmt.Fprintf(writer, "--%s\r\n", boundary)
		fmt.Fprintf(writer, "Content-Type: text/html; charset=utf-8\r\n")
		fmt.Fprintf(writer, "Content-Transfer-Encoding: quoted-printable\r\n")
		fmt.Fprintf(writer, "\r\n")
		fmt.Fprintf(writer, "%s\r\n", mb.encodeQuotedPrintable(mb.request.HTML))
	}
	
	fmt.Fprintf(writer, "--%s--\r\n", boundary)
}

func (mb *MessageBuilder) writeAttachment(writer *multipart.Writer, attachment models.Attachment) error {
	contentType := attachment.ContentType
	if contentType == "" {
		contentType = "application/octet-stream"
	}
	
	header := textproto.MIMEHeader{
		"Content-Type":              []string{fmt.Sprintf("%s; name=\"%s\"", contentType, attachment.Filename)},
		"Content-Transfer-Encoding": []string{"base64"},
		"Content-Disposition":       []string{fmt.Sprintf("attachment; filename=\"%s\"", attachment.Filename)},
	}
	
	part, err := writer.CreatePart(header)
	if err != nil {
		return err
	}
	
	// Decode base64 and re-encode with proper line breaks
	data, err := base64.StdEncoding.DecodeString(attachment.ContentBase64)
	if err != nil {
		return err
	}
	
	encoded := base64.StdEncoding.EncodeToString(data)
	for i := 0; i < len(encoded); i += 76 {
		end := i + 76
		if end > len(encoded) {
			end = len(encoded)
		}
		fmt.Fprintf(part, "%s\r\n", encoded[i:end])
	}
	
	return nil
}

func (mb *MessageBuilder) formatAddress(addr string) string {
	a, err := mail.ParseAddress(addr)
	if err != nil {
		return addr
	}
	if a.Name != "" {
		return fmt.Sprintf("%s <%s>", mime.QEncoding.Encode("utf-8", a.Name), a.Address)
	}
	return a.Address
}

func (mb *MessageBuilder) formatAddresses(addrs []string) string {
	formatted := make([]string, len(addrs))
	for i, addr := range addrs {
		formatted[i] = mb.formatAddress(addr)
	}
	return strings.Join(formatted, ", ")
}

func (mb *MessageBuilder) isReservedHeader(header string) bool {
	reserved := []string{
		"From", "To", "Cc", "Bcc", "Subject", "Date", 
		"Message-ID", "MIME-Version", "Content-Type",
	}
	headerLower := strings.ToLower(header)
	for _, r := range reserved {
		if strings.ToLower(r) == headerLower {
			return true
		}
	}
	return false
}

func (mb *MessageBuilder) generateBoundary() string {
	return fmt.Sprintf("boundary_%s", uuid.New().String())
}

func (mb *MessageBuilder) encodeQuotedPrintable(s string) string {
	var buf bytes.Buffer
	for i := 0; i < len(s); i++ {
		c := s[i]
		if c == '\n' {
			buf.WriteString("\r\n")
		} else if c == '\r' {
			// Skip carriage returns
			continue
		} else if c >= 33 && c <= 126 && c != '=' {
			buf.WriteByte(c)
		} else {
			fmt.Fprintf(&buf, "=%02X", c)
		}
	}
	return buf.String()
}