package notifications

// WhatsAppMessage represents an outbound WhatsApp message using a template.
type WhatsAppMessage struct {
	To           string            `json:"to"`
	TemplateName string            `json:"template_name"`
	Parameters   map[string]string `json:"parameters"`
}

// WhatsAppCommand represents a parsed inbound WhatsApp command from a user.
type WhatsAppCommand struct {
	From    string `json:"from"`
	Command string `json:"command"`
	Args    string `json:"args"`
}

// EmailMessage represents an outbound email.
type EmailMessage struct {
	To       string `json:"to"`
	Subject  string `json:"subject"`
	Body     string `json:"body"`
	HTMLBody string `json:"html_body"`
}

// Supported WhatsApp bot commands.
const (
	CmdStructure = "/structure"
	CmdCapTable  = "/captable"
	CmdVesting   = "/vesting"
	CmdAlerts    = "/alerts"
	CmdHelp      = "/help"
)

// SupportedCommands lists all recognised bot commands.
var SupportedCommands = []string{
	CmdStructure,
	CmdCapTable,
	CmdVesting,
	CmdAlerts,
	CmdHelp,
}
