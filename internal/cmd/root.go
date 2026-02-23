package cmd

import (
	"os"

	"github.com/alecthomas/kong"
)

type Globals struct {
	Profile string `help:"Profile name" env:"MSM_PROFILE"`
	Output  string `help:"Output format (json|plain)" default:"json"`
	Beta    bool   `help:"Use Microsoft Graph beta endpoint"`
	APIBase string `help:"Override Graph base URL"`
}

type CLI struct {
	Globals Globals `embed:""`

	Auth       AuthCmd       `cmd:"" help:"Authenticate with Microsoft identity platform"`
	Graph      GraphCmd      `cmd:"" help:"Make raw Microsoft Graph requests"`
	OneDrive   OneDriveCmd   `cmd:"" name:"onedrive" help:"OneDrive file and folder operations"`
	SharePoint SharePointCmd `cmd:"" name:"sharepoint" help:"SharePoint sites, lists, and libraries"`
	OneNote    OneNoteCmd    `cmd:"" name:"onenote" help:"OneNote operations"`
	Excel      ExcelCmd      `cmd:"" name:"excel" help:"Excel workbook operations"`
	Search     SearchCmd     `cmd:"" name:"search" help:"Microsoft Search operations"`
	Intune     IntuneCmd     `cmd:"" name:"intune" help:"Intune device management operations"`
	Teams      TeamsCmd      `cmd:"" name:"teams" help:"Teams operations"`
	Outlook    OutlookCmd    `cmd:"" name:"outlook" help:"Outlook mail, calendar, and contacts operations"`
}

func Run() error {
	cli := CLI{}
	parser, err := kong.New(&cli,
		kong.Name("msm"),
		kong.Description("Microsoft 365 CLI (msmcli)"),
		kong.Bind(&cli.Globals),
	)
	if err != nil {
		return err
	}
	ctx, err := parser.Parse(os.Args[1:])
	if err != nil {
		return err
	}
	return ctx.Run()
}
