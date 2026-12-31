package greg

// groups returns all commands in the order of the help.
func groups() []group {
	return []group{
		{"Projects", []*command{
			{name: "new", args: "<Name> [flags]", about: "create an application", details: newHelp, alone: true, run: (*cli).new},
			{name: "dev", args: "[flags] [-- arguments]", about: "run it, and apply changes while you work", details: devHelp, run: (*cli).dev},
			{name: "run", args: "[flags] [-- arguments]", about: "run it once", details: runHelp, run: (*cli).run},
			{name: "test", args: "[arguments of go test]", about: "run the tests", details: testHelp, run: (*cli).test},
			{name: "build", args: "[flags]", about: "compile it to a single file", details: buildHelp, run: (*cli).build},
			{name: "package", args: "[flags] [package]", about: "make an application to install, with an icon", details: packageHelp, run: (*cli).pack},
		}},
		{"Generating code", makeCommands()},
		{"Finding mistakes", []*command{
			{name: "events", args: "[words] [flags]", about: "show which controller handles which event, and what is wrong there", details: eventsHelp, run: (*cli).events},
			{name: "drive", args: "[commands] [flags]", about: "use the application without a window, for agents and scripts", details: driveHelp, run: (*cli).drive},
		}},
		{"What there is", []*command{
			{name: "list:components", args: "[words]", about: "list the components of the project, and the ready-made ones", details: listComponentsHelp, run: (*cli).listComponents},
			{name: "list:widgets", args: "[words]", about: "list all ready-made components, with what they are for", details: listWidgetsHelp, run: (*cli).listWidgets},
		}},
		{"Looks", []*command{
			{name: "styles", args: "build|validate|watch [flags] [files or folders]", about: "compile stylesheets", details: stylesHelp, run: (*cli).styles},
			{name: "themes", about: "list the built-in themes", run: (*cli).themes},
			{name: "icons", args: "[part of the name]", about: "find a built-in icon", run: (*cli).icons},
			{name: "icon", args: "<image>", about: "set the icon of the application", details: iconHelp, run: (*cli).icon},
		}},
		{"Maintenance", []*command{
			{name: "doctor", about: "look for problems with the installation and the project", details: doctorHelp, alone: true, run: (*cli).doctor},
			{name: "upgrade", args: "[version]", about: "use a newer version of GoReactGUI", details: upgradeHelp, alone: true, run: (*cli).upgrade},
			{name: "version", about: "show the versions of greg and GoReactGUI", alone: true, run: (*cli).printVersion},
		}},
	}
}
