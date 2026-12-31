package trace

import "testing"

func TestShort(t *testing.T) {
	for in, want := range map[string]string{
		"main.App": "App", "main.(*AppController).OnLogOut": "AppController.OnLogOut", "main.App.func1": "App.func1",
		"example.com/a/components/loginform.LoginForm":                          "LoginForm",
		"example.com/a/components/loginform.(*LoginFormController).OnSubmit-fm": "LoginFormController.OnSubmit",
		"example.com/a/components/selectcomponent.Select":                       "Select",
		"example.com/a/components/counter.Counter.func2":                        "Counter.func2",
		"example.com/a/components/loginform.ask":                                "loginform.ask",
		"example.com/a/log.LoginForm":                                           "log.LoginForm",
		"example.com/a/pages.Home":                                              "pages.Home",
		"example.com/a/widgets.List[...].func1":                                 "widgets.List.func1",
	} {
		if got := Short(in); got != want {
			t.Errorf("Short(%q) = %q, want %q", in, got, want)
		}
	}
}
