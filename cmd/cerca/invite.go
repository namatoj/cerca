package main

import (
	"flag"
	"gomod.cblgh.org/cerca/database"
	"os"
)

func invite() {
	var dbPath string
	var amount int
	var label string
	var reusable bool

	inviteFlags := flag.NewFlagSet("invite", flag.ExitOnError)
	inviteFlags.StringVar(&dbPath, "database", "", "full path to the forum database; e.g. ./data/forum.db")
	inviteFlags.IntVar(&amount, "amount", 1, "number of invites of the new invitation batch")
	inviteFlags.StringVar(&label, "label", "", "label of the invitation batch")
	inviteFlags.BoolVar(&reusable, "reusable", false, "set the invite to be reusable")

	help := createHelpString("invite", []string{
		`cerca invite -database "<path/to/forum.db>"`,
	})
	inviteFlags.Usage = func() { usage(help, inviteFlags) }
	inviteFlags.Parse(os.Args[2:])

	// if run without flags, print the help info
	if inviteFlags.NFlag() == 0 {
		inviteFlags.Usage()
		return
	}

	if dbPath == "" {
		complain(help)
	}

	// check if database exists! we dont wanna create a new db in this case ':)
	if !database.CheckExists(dbPath) {
		complain("couldn't find database at %s", dbPath)
	}

	db := database.InitDB(dbPath)

	systemUserid := db.GetSystemUserID()
	err := db.CreateInvites(systemUserid, amount, label, reusable)

	if err != nil {
		complain("invitation creation failed (%v)", err)
	}

	// TODO: Think about if invitation creation should be added to moderation log
	// if so take inspiration from cmd/cerca/reset.go and
	// db.AddModerationLog...

	inform("Successfully created invitation")
	//inform("New invitation url: %s", invitationUrl)
}
