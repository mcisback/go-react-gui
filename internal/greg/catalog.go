package greg

// event is something that a widget reports.
type event struct {
	name  string // Click for OnClick
	typ   string // of the function
	about string // when it happens
}

// prop is a property of the generated component.
type prop struct{ name, typ, about string }

// widget is a ready-made component that "greg make:component" can start from.
type widget struct {
	name  string // of the function
	pkg   string
	group string
	page  string // in docs/widgets
	about string // "a button …"
	words string // by which names are recognized, separated by commas; the name itself is one of them

	// value is the type of the value that the user changes. The component then has the
	// properties Value and OnChange.
	value  string
	events []event
	props  []prop
	// open widgets are visible for as long as they are rendered, and have a property OnClose.
	open bool
	// Code before the result, and the result. In both, {{label}} is the text from the name,
	// {{on "Click"}} the function for an event, {{call "Click" "x"}} a call of it, {{icon "Star"}} an icon
	// that fits the name, and {{if has "delete"}} asks for words in the name.
	setup, code string

	// make is the generator that creates it instead, such as form.
	make string
	// inline widgets are used directly. A component of their own would make no sense.
	inline bool
}

func click(about string) []event { return []event{{"Click", "func()", about}} }

const byClick = "on a click, and on Enter or Space"

// catalog contains all ready-made components in the order of the guide.
var catalog = []*widget{
	// Buttons
	{name: "Button", pkg: "ui", group: "Buttons", page: "buttons.md#button", about: "a button with a text", words: "button,btn",
		events: click(byClick),
		code:   `ui.ButtonWithProps(ui.ButtonProps{Text: {{label}}, {{if has "delete" "remove"}}Variant: ui.Danger, {{else if has "cancel" "close" "back"}}Variant: ui.Ghost, {{end}}OnClick: {{on "Click"}}})`},
	{name: "ActionButton", pkg: "widgets", group: "Buttons", page: "buttons.md#actionbutton", about: "a button with an icon that can show progress", words: "button,btn,submit button,loading button",
		events: click(byClick), setup: "loading := ui.UseState(ctx, \"loading\", false) // set it to true while something is in progress\n",
		code: `widgets.ActionButton(widgets.ActionButtonProps{Text: {{label}}, Icon: {{icon "Check"}}, Loading: loading.Get(), OnClick: {{on "Click"}}})`},
	{name: "IconButton", pkg: "widgets", group: "Buttons", page: "buttons.md#iconbutton", about: "a button that is only an icon", words: "button,btn",
		events: click(byClick), code: `widgets.IconButton(widgets.IconButtonProps{Icon: {{icon "Star"}}, Label: {{label}}, Variant: ui.Ghost, OnClick: {{on "Click"}}})`},
	{name: "ToggleButton", pkg: "widgets", group: "Buttons", page: "buttons.md#togglebutton", about: "a button that stays pressed", words: "button,btn,toggle",
		value: "bool", code: `widgets.ToggleButton(widgets.ToggleButtonProps{Text: {{label}}, Icon: {{icon "Star"}}, Value: p.Value, OnChange: p.OnChange})`},
	{name: "CopyButton", pkg: "widgets", group: "Buttons", page: "buttons.md#copybutton", about: "a button that copies a text to the clipboard", words: "button,btn,copy",
		props: []prop{{"Copy", "string", "the text for the clipboard"}}, code: `widgets.CopyButton(widgets.CopyButtonProps{Text: p.Copy, Label: {{label}}})`},
	{name: "MenuButton", pkg: "widgets", group: "Buttons", page: "buttons.md#menubutton", about: "a button that opens a menu", words: "button,btn,menu,dropdown,dropdown menu",
		events: []event{{"Select", "func(string)", "when an entry of the menu is chosen; receives its label"}}, setup: menuItems,
		code: `widgets.MenuButton(widgets.MenuButtonProps{Text: {{label}}, Variant: ui.Outlined, Items: widgets.Items(item("Rename"), item("Duplicate"), item("Delete"))})`},
	{name: "SplitButton", pkg: "widgets", group: "Buttons", page: "buttons.md#splitbutton", about: "a button with a menu for other actions next to it", words: "button,btn",
		events: []event{{"Click", "func()", "on a click on the button itself"}, {"Select", "func(string)", "when an entry of the menu is chosen; receives its label"}}, setup: menuItems,
		code: `widgets.SplitButton(widgets.MenuButtonProps{Text: {{label}}, OnClick: {{on "Click"}}, Items: widgets.Items(item("In the background"), item("Later"))})`},
	{name: "ButtonGroup", pkg: "widgets", group: "Buttons", page: "buttons.md#buttongroup", about: "several connected buttons", words: "button,btn,buttons,button bar",
		events: []event{{"Select", "func(string)", "on a click on one of them; receives its text"}},
		setup:  "button := func(text string) ui.Node {\n\treturn ui.ButtonWithProps(ui.ButtonProps{Text: text, Variant: ui.Outlined, OnClick: func() { {{call \"Select\" \"text\"}} }})\n}\n",
		code:   `widgets.ButtonGroup(button("Left"), button("Center"), button("Right"))`},

	// Text and number inputs
	{name: "Input", pkg: "widgets", group: "Text and number inputs", page: "inputs.md#input", about: "a field for a text, with a label", value: "string",
		words:  "text input,input text,text field,field,textbox,text box,entry,email,mail,password,phone,url,username,name,address",
		events: []event{{"Submit", "func()", "on Enter"}},
		code:   `widgets.Input(widgets.InputProps{Label: {{label}}, {{if has "password" "secret"}}Password: true, {{end}}{{if has "email" "mail"}}Icon: icons.Mail, {{end}}{{if has "username" "user"}}Icon: icons.User, {{end}}Value: p.Value, OnChange: p.OnChange, OnSubmit: p.OnSubmit})`},
	{name: "TextArea", pkg: "ui", group: "Text and number inputs", page: "inputs.md#textfield-and-textarea", about: "a field for several lines of text", value: "string",
		words: "textarea,text area,multiline,input text,text input,message,comment,comments,notes,description,editor,text editor",
		setup: "value := ui.UseBinding(ctx, \"value\", p.Value, \"\", p.OnChange)\n",
		code:  `ui.TextArea(ui.TextAreaProps{TextFieldProps: ui.TextFieldProps{Value: value.Get(), OnChange: value.Set, Placeholder: {{label}}}, Rows: 4})`},
	{name: "TextField", pkg: "ui", group: "Text and number inputs", page: "inputs.md#textfield-and-textarea", about: "a bare field for a text, without a label", value: "string",
		words: "text field,field,input,text input,input text,textbox", events: []event{{"Submit", "func()", "on Enter"}},
		setup: "value := ui.UseBinding(ctx, \"value\", p.Value, \"\", p.OnChange)\n",
		code:  `ui.TextField(ui.TextFieldProps{Value: value.Get(), OnChange: value.Set, OnSubmit: p.OnSubmit, Placeholder: {{label}}})`},
	{name: "SearchInput", pkg: "widgets", group: "Text and number inputs", page: "inputs.md#searchinput", about: "a field for a search", words: "search,search field,search box,search bar,input,finder", value: "string",
		events: []event{{"Submit", "func()", "on Enter"}}, code: `widgets.SearchInput(widgets.InputProps{Placeholder: {{label}}, Value: p.Value, OnChange: p.OnChange, OnSubmit: p.OnSubmit})`},
	{name: "NumberInput", pkg: "widgets", group: "Text and number inputs", page: "inputs.md#numberinput", about: "a field for a number, with buttons", words: "number,number field,input,amount,quantity,price,stepper,spin box", value: "float64",
		code: `widgets.Field(widgets.FieldProps{Label: {{label}}}, widgets.NumberInput(widgets.NumberInputProps{Value: p.Value, OnChange: p.OnChange, Min: 0, Max: 100}))`},
	{name: "TagInput", pkg: "widgets", group: "Text and number inputs", page: "inputs.md#taginput", about: "a field for a list of words", words: "tag,tags,tags input,input,keywords", value: "[]string",
		code: `widgets.Field(widgets.FieldProps{Label: {{label}}}, widgets.TagInput(widgets.TagInputProps{Value: p.Value, OnChange: p.OnChange, Placeholder: "Add one"}))`},
	{name: "PinInput", pkg: "widgets", group: "Text and number inputs", page: "inputs.md#pininput", about: "a field for a code of digits", words: "pin,code input,otp,verification code,input", value: "string",
		events: []event{{"Complete", "func(string)", "when all digits are entered; receives the code"}}, code: `widgets.PinInput(widgets.PinInputProps{Length: 6, Value: p.Value, OnChange: p.OnChange, OnComplete: p.OnComplete})`},
	{name: "Field", pkg: "widgets", group: "Text and number inputs", page: "inputs.md#field", about: "a label and help around any control", words: "field,labeled field", value: "float64",
		code: `widgets.Field(widgets.FieldProps{Label: {{label}}, Help: "An explanation"}, widgets.Slider(widgets.SliderProps{Value: p.Value, OnChange: p.OnChange}))`},

	// Choices
	{name: "Checkbox", pkg: "ui", group: "Choices", page: "choices.md#checkbox", about: "a box for yes or no", words: "checkbox,check box,check,agreement,consent", value: "bool",
		setup: "value := ui.UseBinding(ctx, \"value\", p.Value, false, p.OnChange)\n", code: `ui.Checkbox(ui.CheckProps{Label: {{label}}, Checked: value.Get(), OnChange: value.Set})`},
	{name: "Switch", pkg: "ui", group: "Choices", page: "choices.md#switch", about: "a switch for on or off", words: "switch,toggle", value: "bool",
		setup: "value := ui.UseBinding(ctx, \"value\", p.Value, false, p.OnChange)\n", code: `ui.Switch(ui.CheckProps{Label: {{label}}, Checked: value.Get(), OnChange: value.Set})`},
	{name: "RadioGroup", pkg: "widgets", group: "Choices", page: "choices.md#radiogroup", about: "one of a few choices below each other", words: "radio,radios,radio buttons,choice,options", value: "string",
		code: `widgets.RadioGroup(widgets.GroupProps[string]{Options: widgets.Options("Small", "Medium", "Large"), Value: p.Value, OnChange: p.OnChange})`},
	{name: "Radio", pkg: "ui", group: "Choices", page: "choices.md#radio", about: "a single button of a group of choices", words: "radio,radio button",
		props: []prop{{"Checked", "bool", "whether it is the chosen one"}}, events: []event{{"Select", "func()", "when the user chooses it"}},
		code: `ui.Radio(ui.RadioProps{Label: {{label}}, Checked: p.Checked, OnSelect: p.OnSelect})`},
	{name: "Segmented", pkg: "widgets", group: "Choices", page: "choices.md#segmented", about: "one of a few choices next to each other", words: "segments,choice,view switcher,switcher", value: "string",
		code: `widgets.Segmented(widgets.GroupProps[string]{Options: widgets.Options("Day", "Week", "Month"), Value: p.Value, OnChange: p.OnChange})`},
	{name: "Select", pkg: "widgets", group: "Choices", page: "choices.md#select", about: "a list that opens, for one of many choices", words: "select,dropdown,drop down,combo box,combobox,picker,choice,selector,select box", value: "string",
		code: `widgets.Field(widgets.FieldProps{Label: {{label}}}, widgets.Select(widgets.SelectProps[string]{Options: widgets.Options("First", "Second", "Third"), Value: p.Value, OnChange: p.OnChange, Placeholder: "Choose"}))`},
	{name: "MultiSelect", pkg: "widgets", group: "Choices", page: "choices.md#multiselect", about: "a list that opens, for several choices", words: "select,dropdown,multi,picker,selector", value: "[]string",
		code: `widgets.Field(widgets.FieldProps{Label: {{label}}}, widgets.MultiSelect(widgets.MultiSelectProps[string]{Options: widgets.Options("First", "Second", "Third"), Value: p.Value, OnChange: p.OnChange, Placeholder: "None"}))`},
	{name: "CheckboxGroup", pkg: "widgets", group: "Choices", page: "choices.md#checkboxgroup", about: "several choices with check marks", words: "checkbox,checkboxes,checks,check list,checklist,options", value: "[]string",
		code: `widgets.CheckboxGroup(widgets.CheckboxGroupProps[string]{All: "All", Options: widgets.Options("First", "Second"), Value: p.Value, OnChange: p.OnChange})`},
	{name: "Slider", pkg: "widgets", group: "Choices", page: "choices.md#slider", about: "a number on a scale", words: "slider,volume,range,brightness", value: "float64",
		events: []event{{"Commit", "func(float64)", "once at the end of dragging"}},
		code:   `widgets.Field(widgets.FieldProps{Label: {{label}}}, widgets.Slider(widgets.SliderProps{Value: p.Value, OnChange: p.OnChange, OnCommit: p.OnCommit, Min: 0, Max: 100}))`},
	{name: "RangeSlider", pkg: "widgets", group: "Choices", page: "choices.md#rangeslider", about: "a smallest and a largest value on a scale", words: "slider,range", value: "widgets.Range",
		code: `widgets.Field(widgets.FieldProps{Label: {{label}}}, widgets.RangeSlider(widgets.RangeSliderProps{Value: p.Value, OnChange: p.OnChange, Max: 100}))`},
	{name: "Rating", pkg: "widgets", group: "Choices", page: "choices.md#rating", about: "a number of stars", words: "rating,stars,score,review", value: "int",
		code: `widgets.Rating(widgets.RatingProps{Value: p.Value, OnChange: p.OnChange})`},
	{name: "ColorSwatches", pkg: "widgets", group: "Choices", page: "choices.md#colorswatches", about: "one of a few colors", words: "color,colors,color picker,swatches,palette,accent", value: "ui.Color",
		code: `widgets.ColorSwatches(widgets.SwatchesProps{Colors: []ui.Color{ui.Hex("#2563eb"), ui.Hex("#7c3aed"), ui.Hex("#16a34a"), ui.Hex("#ea580c")}, Value: p.Value, OnChange: p.OnChange})`},

	// Dates and times
	{name: "DatePicker", pkg: "widgets", group: "Dates and times", page: "dates.md#datepicker", about: "a field for a date, with a calendar", words: "date,date input,date field,birthday,deadline,day picker,picker", value: "time.Time",
		code: `widgets.Field(widgets.FieldProps{Label: {{label}}}, widgets.DatePicker(widgets.DatePickerProps{Value: p.Value, OnChange: p.OnChange}))`},
	{name: "Calendar", pkg: "widgets", group: "Dates and times", page: "dates.md#calendar", about: "a month to choose a day from", words: "month,date", value: "time.Time",
		code: `widgets.Calendar(widgets.CalendarProps{Value: p.Value, OnChange: p.OnChange})`},
	{name: "TimeInput", pkg: "widgets", group: "Dates and times", page: "dates.md#timeinput", about: "a field for a time of day", words: "time,time picker,time field,clock input,alarm", value: "time.Duration",
		code: `widgets.Field(widgets.FieldProps{Label: {{label}}}, widgets.TimeInput(widgets.TimeInputProps{Value: p.Value, OnChange: p.OnChange}))`},

	// Forms
	{name: "Form", pkg: "widgets", group: "Forms", page: "forms.md", about: "a form that checks and saves what is entered", words: "form", make: "form"},

	// Text
	{name: "Text", pkg: "ui", group: "Text", page: "text.md#text", about: "a text", words: "text", code: `ui.Text({{label}})`},
	{name: "TextWithProps", pkg: "ui", group: "Text", page: "text.md#text", about: "a text with classes for a stylesheet", words: "styled text", code: `ui.TextWithProps(ui.TextProps{CSSClasses: []string{"muted"}}, {{label}})`},
	{name: "StyledText", pkg: "ui", group: "Text", page: "text.md#text", about: "a text with its own size and color", words: "logo text,big text", code: `ui.StyledText(ui.TextStyle{Size: 24, Weight: ui.WeightBold}, {{label}})`},
	{name: "Heading", pkg: "widgets", group: "Text", page: "text.md#heading-paragraph-caption-label", about: "a heading", words: "heading,title,headline,header", code: `widgets.Heading(1, {{label}})`},
	{name: "Paragraph", pkg: "widgets", group: "Text", page: "text.md#heading-paragraph-caption-label", about: "a longer text", words: "paragraph,description,intro,text", code: `widgets.Paragraph({{label}})`},
	{name: "Caption", pkg: "widgets", group: "Text", page: "text.md#heading-paragraph-caption-label", about: "a small, muted text", words: "caption,hint,subtitle,note", code: `widgets.Caption({{label}})`},
	{name: "Label", pkg: "widgets", group: "Text", page: "text.md#heading-paragraph-caption-label", about: "the name of a control", words: "label", code: `widgets.Label({{label}})`},
	{name: "ErrorText", pkg: "widgets", group: "Text", page: "text.md#errortext", about: "a message about a mistake", words: "error,error message,problem", code: `widgets.ErrorText({{label}})`},
	{name: "Truncated", pkg: "widgets", group: "Text", page: "text.md#truncated", about: "a text that is cut off after some lines", words: "excerpt,summary,teaser", code: `widgets.Truncated({{label}}, 2)`},
	{name: "SelectableText", pkg: "widgets", group: "Text", page: "text.md#selectabletext", about: "a text that can be selected and copied", words: "serial number,text", code: `widgets.SelectableText({{label}})`},
	{name: "Link", pkg: "widgets", group: "Text", page: "text.md#link", about: "a text that can be clicked", words: "link,hyperlink", events: click(byClick), code: `widgets.Link({{label}}, {{on "Click"}})`},
	{name: "Code", pkg: "widgets", group: "Text", page: "text.md#code-codeblock-kbd", about: "a short piece of code in a text", words: "code", code: `widgets.Code({{label}})`},
	{name: "CodeBlock", pkg: "widgets", group: "Text", page: "text.md#code-codeblock-kbd", about: "several lines of code", words: "code,snippet,source", code: `widgets.CodeBlock({{label}})`},
	{name: "Kbd", pkg: "widgets", group: "Text", page: "text.md#code-codeblock-kbd", about: "keys of the keyboard", words: "keys,key hint", code: `widgets.Kbd("Ctrl", "K")`},
	{name: "Quote", pkg: "widgets", group: "Text", page: "text.md#quote", about: "a quotation", words: "quote,quotation,testimonial", code: `widgets.Quote(ui.Text({{label}}), widgets.Caption("Who said it"))`},
	{name: "Icon", pkg: "ui", group: "Text", page: "text.md#icon", about: "an icon", words: "icon,symbol", code: `ui.Icon(ui.IconProps{Icon: {{icon "Star"}}, Size: 24})`},
	{name: "Image", pkg: "ui", group: "Text", page: "text.md#image", about: "a picture", words: "image,picture,photo,logo,thumbnail,banner",
		props: []prop{{"Bitmap", "*ui.Bitmap", "the picture; make it once with ui.NewBitmap"}}, setup: "if p.Bitmap == nil {\n\treturn nil // still loading\n}\n",
		code: `ui.Image(p.Bitmap, ui.ImageProps{Width: ui.Px(160)})`},

	// Containers
	{name: "Column", pkg: "ui", group: "Containers", page: "containers.md#column-and-row", about: "elements below each other", words: "column,stack,section,panel,footer,view", code: `ui.ColumnWithProps(ui.StackProps{Gap: 12}, ui.Text({{label}}), ui.Text("Below"))`},
	{name: "Row", pkg: "ui", group: "Containers", page: "containers.md#column-and-row", about: "elements next to each other", words: "row,line,bar,header,footer,item", code: `ui.RowWithProps(ui.StackProps{Gap: 12, Align: ui.AlignCenter}, ui.Text({{label}}), ui.Spacer(), ui.Text("At the end"))`},
	{name: "Listen", pkg: "ui", group: "Containers", page: "containers.md#listen", about: "hover and focus events for any elements", words: "listen,listener", inline: true,
		code: "ui.Listen(ui.Listeners{OnHover: func(over bool) { log.Print(\"hover \", over) }}, ui.Button(\"Save\", save))"},
	{name: "Spacer", pkg: "ui", group: "Containers", page: "containers.md#spacer-and-divider", about: "the free space in a row or column", words: "spacer", inline: true, code: `ui.Spacer()`},
	{name: "Divider", pkg: "ui", group: "Containers", page: "containers.md#spacer-and-divider", about: "a line in a column", words: "divider", inline: true, code: `ui.Divider()`},
	{name: "VerticalDivider", pkg: "ui", group: "Containers", page: "containers.md#spacer-and-divider", about: "a line in a row", words: "vertical divider", inline: true, code: `ui.VerticalDivider()`},
	{name: "Wrap", pkg: "ui", group: "Containers", page: "containers.md#wrap", about: "elements in lines that wrap", words: "wrap,flow,chips,badges", code: `ui.WrapWithProps(ui.StackProps{Gap: 8}, ui.Text({{label}}), ui.Text("Second"), ui.Text("Third"))`},
	{name: "Grid", pkg: "ui", group: "Containers", page: "containers.md#grid", about: "elements in columns of equal width", words: "grid,tiles,cards", code: `ui.GridWithProps(ui.GridProps{MinColumn: 160, Gap: 12}, ui.Text({{label}}), ui.Text("Second"), ui.Text("Third"))`},
	{name: "Stack", pkg: "ui", group: "Containers", page: "containers.md#stack", about: "elements on top of each other", words: "stack,layers,overlay", code: `ui.Stack(ui.Text({{label}}))`},
	{name: "Box", pkg: "ui", group: "Containers", page: "containers.md#box", about: "a box that can be styled and clicked", words: "box,tile,area,panel,container",
		events: []event{{"Click", "func(*ui.PointerEvent)", byClick}, {"Hover", "func(over bool)", "when the pointer comes and goes"}},
		code: `ui.BoxWithProps(ui.BoxProps{
	CSSClasses: []string{"card"}, Focusable: true, Cursor: ui.CursorPointer, OnClick: {{on "Click"}},
	OnPointerEnter: func(*ui.PointerEvent) { {{call "Hover" "true"}} },
	OnPointerLeave: func(*ui.PointerEvent) { {{call "Hover" "false"}} },
}, ui.Text({{label}}))`},
	{name: "ScrollView", pkg: "ui", group: "Containers", page: "containers.md#scrollview", about: "content that scrolls", words: "scroll,scroll area,scrollable,feed,log",
		setup: "var rows []ui.Node\nfor i := range 30 {\n\trows = append(rows, ui.Text(fmt.Sprint({{label}}, \" \", i+1)))\n}\n", code: `ui.ScrollViewWithProps(ui.ScrollProps{Gap: 6, Style: ui.Style{Height: ui.Px(200)}}, rows...)`},
	{name: "VirtualList", pkg: "ui", group: "Containers", page: "containers.md#virtuallist", about: "any number of rows of the same height", words: "list,rows,log",
		code: `ui.VirtualList(ui.VirtualListProps{Count: 10_000, RowHeight: 26, Style: ui.Style{Height: ui.Px(200)}, Row: func(i int) ui.Node { return ui.Text(fmt.Sprint({{label}}, " ", i+1)) }})`},
	{name: "SplitView", pkg: "widgets", group: "Containers", page: "containers.md#splitview", about: "two areas with a line that can be dragged", words: "split,splitter,split pane,panes",
		code: `widgets.SplitViewWithProps(widgets.SplitViewProps{Default: 200, Min: 100}, ui.Text({{label}}), ui.Text("The other side"))`},
	{name: "Card", pkg: "widgets", group: "Containers", page: "containers.md#card", about: "a card with a title and a footer", words: "card,panel,section",
		events: click("on a click on the button in the footer"),
		code: `widgets.CardWithProps(widgets.CardProps{
	Title: {{label}}, Description: "A short description",
	Footer: []ui.Node{ui.Button("OK", {{on "Click"}})},
}, widgets.Paragraph("The content of the card."))`},
	{name: "StatCard", pkg: "widgets", group: "Containers", page: "containers.md#statcard", about: "a number with its development", words: "card,stat,stats,statistic,metric,kpi",
		props: []prop{{"Value", "string", "the number, as text"}, {"Change", "float64", "in percent, compared to before"}},
		code:  `widgets.StatCard(widgets.StatCardProps{Label: {{label}}, Value: p.Value, Change: p.Change, Icon: {{icon "Chart"}}})`},
	{name: "GroupBox", pkg: "widgets", group: "Containers", page: "containers.md#groupbox", about: "a title above related controls", words: "group,options,settings", code: `widgets.GroupBox({{label}}, ui.Text("The first control"), ui.Text("The second one"))`},
	{name: "DescriptionList", pkg: "widgets", group: "Containers", page: "containers.md#descriptionlist", about: "names and values in two columns", words: "description list,details,properties,info,list",
		code: `widgets.DescriptionList(widgets.Detail{Label: "Name", Value: {{label}}}, widgets.Detail{Label: "Status", Node: widgets.Badge("Active", widgets.Success)})`},
	{name: "Avatar", pkg: "widgets", group: "Containers", page: "containers.md#avatar", about: "the initials of a person in a circle", words: "avatar,user picture,profile picture", props: []prop{{"Person", "string", "the name of the person"}}, code: `widgets.Avatar(p.Person, 40)`},
	{name: "Collapsible", pkg: "widgets", group: "Containers", page: "containers.md#collapsible", about: "a section that opens and closes", words: "collapsible,expander,section,disclosure", code: `widgets.Collapsible(widgets.CollapsibleProps{Title: {{label}}, Default: true}, ui.Text("Only visible while it is open"))`},
	{name: "Accordion", pkg: "widgets", group: "Containers", page: "containers.md#accordion", about: "several sections, of which one is open", words: "accordion,faq",
		code: `widgets.Accordion(widgets.AccordionProps{Items: []widgets.AccordionItem{
	{Title: {{label}}, Content: ui.Text("The first section")},
	{Title: "Another one", Content: ui.Text("The second section")},
}})`},

	// Navigation
	{name: "NavList", pkg: "widgets", group: "Navigation", page: "navigation.md#navlist", about: "the entries of a sidebar", words: "nav,navigation,sidebar,side bar,side menu,menu,nav bar,navbar", value: "string",
		code: `widgets.NavList(widgets.NavListProps{Value: p.Value, OnChange: p.OnChange, Default: "Home", Items: []widgets.NavItem{{open}}Label: "Home", Icon: icons.Home}, {Label: "Settings", Icon: icons.Settings{{close}}})`},
	{name: "Tabs", pkg: "widgets", group: "Navigation", page: "navigation.md#tabs", about: "several pages in the same place", words: "tabs,tab,tab bar", value: "string",
		code: `widgets.Tabs(widgets.TabsProps{Value: p.Value, OnChange: p.OnChange, Default: "First", Items: []widgets.TabItem{{open}}Label: "First", Content: ui.Text("The first page")}, {Label: "Second", Content: ui.Text("The second page"){{close}}})`},
	{name: "Breadcrumb", pkg: "widgets", group: "Navigation", page: "navigation.md#breadcrumb", about: "where the user is, and the way back", words: "breadcrumb,breadcrumbs,path,trail",
		events: []event{{"Select", "func(string)", "on a click on an entry; receives its label"}}, setup: "crumb := func(label string) widgets.Crumb {\n\treturn widgets.Crumb{Label: label, OnClick: func() { {{call \"Select\" \"label\"}} }}\n}\n",
		code: `widgets.Breadcrumb(4, crumb("Home"), crumb("Projects"), crumb({{label}}))`},
	{name: "Pagination", pkg: "widgets", group: "Navigation", page: "navigation.md#pagination", about: "numbers of pages", words: "pagination,pager,pages", value: "int", props: []prop{{"Pages", "int", "the number of pages"}},
		code: `widgets.Pagination(widgets.PaginationProps{Pages: max(1, p.Pages), Value: p.Value, OnChange: p.OnChange})`},
	{name: "Steps", pkg: "widgets", group: "Navigation", page: "navigation.md#steps", about: "how far the user has come", words: "steps,wizard,stepper,progress steps", props: []prop{{"Now", "int", "the current step, beginning with 0"}}, code: `widgets.Steps(p.Now, "First", "Second", "Third")`},

	// Menus and commands
	{name: "ContextMenu", pkg: "widgets", group: "Menus and commands", page: "menus.md#contextmenu", about: "a menu for a right click", words: "context menu,right click menu,menu",
		events: []event{{"Select", "func(string)", "when an entry is chosen; receives its label"}}, setup: menuItems,
		code: `widgets.ContextMenu(widgets.Items(item("Rename"), item("Delete")), ui.Text({{label}}))`},
	{name: "Menu", pkg: "widgets", group: "Menus and commands", page: "menus.md#menu", about: "an open menu", words: "menu,popup menu", open: true,
		events: []event{{"Select", "func(string)", "when an entry is chosen; receives its label"}}, setup: menuItems,
		code: `widgets.Menu(widgets.MenuProps{OnClose: p.OnClose, Items: widgets.Items(item("First"), item("Second"))})`},
	{name: "MenuBar", pkg: "widgets", group: "Menus and commands", page: "menus.md#menubar", about: "the menus at the top of a window", words: "menu bar,menubar,main menu,menu",
		events: []event{{"Select", "func(string)", "when an entry is chosen; receives its label"}}, setup: menuItems,
		code: `widgets.MenuBar([]widgets.MenuItem{
	{Command: widgets.Command{Label: "File"}, Items: widgets.Items(item("New"), item("Open"), item("Save"))},
	{Command: widgets.Command{Label: "Edit"}, Items: widgets.Items(item("Undo"), item("Redo"))},
})`},
	{name: "SystemMenuBar", pkg: "widgets", group: "Menus and commands", page: "menus.md#systemmenubar", about: "the menus at the top of the screen on macOS, and of the window elsewhere", words: "system menu,mac menu,native menu,macos menu bar",
		events: []event{{"Select", "func(string)", "when an entry is chosen; receives its label"}}, setup: menuItems,
		code: `widgets.SystemMenuBar([]widgets.MenuItem{
	{Command: widgets.Command{Label: "File"}, Items: widgets.Items(item("New"), item("Open"), item("Save"))},
	{Command: widgets.Command{Label: "Edit"}, Items: widgets.Items(item("Undo"), item("Redo"))},
})`},
	{name: "Toolbar", pkg: "widgets", group: "Menus and commands", page: "menus.md#toolbar", about: "commands as buttons with icons", words: "toolbar,tool bar,tools,actions,bar",
		events: []event{{"Select", "func(string)", "on a click on a button; receives its label"}},
		setup:  "item := func(label string, icon *icons.Icon) widgets.Command {\n\treturn widgets.Command{Label: label, Icon: icon, Run: func() { {{call \"Select\" \"label\"}} }}\n}\n",
		code:   `widgets.Toolbar([]widgets.Command{item("New", icons.Plus), item("Save", icons.Save), {}, item("Delete", icons.Trash)})`},
	{name: "StatusBar", pkg: "widgets", group: "Menus and commands", page: "menus.md#statusbar", about: "a line at the bottom of a window", words: "status bar,statusbar,status,bar,footer", code: `widgets.StatusBar(ui.Text({{label}}), ui.Spacer(), ui.Text("Ready"))`},
	{name: "Shortcuts", pkg: "widgets", group: "Menus and commands", page: "menus.md#shortcuts", about: "keys for everything inside", words: "shortcuts,hotkeys,key bindings",
		events: []event{{"Save", "func()", "on Ctrl+S, or ⌘S on macOS"}},
		code: `widgets.Shortcuts([]widgets.Command{
	{Label: "Save", Run: {{on "Save"}}, Shortcut: widgets.Shortcut{Key: ui.KeyS, Primary: true}},
}, ui.Text({{label}}))`},
	{name: "CommandPalette", pkg: "widgets", group: "Menus and commands", page: "menus.md#commandpalette", about: "a search for commands", words: "command palette,commands,launcher,quick open,palette", open: true,
		events: []event{{"Select", "func(string)", "when a command is chosen; receives its label"}}, setup: menuItems,
		code: `widgets.CommandPalette(widgets.CommandPaletteProps{OnClose: p.OnClose, Commands: []widgets.Command{item("Save"), item("Settings"), item("Quit")}})`},

	// Dialogs, messages and popups
	{name: "Dialog", pkg: "widgets", group: "Dialogs, messages and popups", page: "overlays.md#dialog", about: "a dialog inside of the window", words: "dialog,modal,popup,prompt", make: "dialog"},
	{name: "ConfirmDialog", pkg: "widgets", group: "Dialogs, messages and popups", page: "overlays.md#confirmdialog", about: "a question before something happens", words: "dialog,confirm,confirmation,question,alert dialog,modal", open: true,
		events: []event{{"Confirm", "func()", "when the user agrees"}},
		setup:  "confirm := func() {\n\t{{call \"Confirm\"}}\n\tp.OnClose()\n}\n",
		code:   `widgets.ConfirmDialog(widgets.ConfirmDialogProps{Title: {{title}} + "?", Text: "This cannot be undone.", Confirm: "Yes", {{if has "delete" "remove"}}Destructive: true, Tone: widgets.Danger, {{end}}OnConfirm: confirm, OnCancel: p.OnClose})`},
	{name: "Drawer", pkg: "widgets", group: "Dialogs, messages and popups", page: "overlays.md#drawer", about: "a panel at the side of the window", words: "drawer,side panel,sheet,panel", open: true,
		code: `widgets.Drawer(widgets.DrawerProps{Title: {{label}}, OnClose: p.OnClose}, ui.Text("The content of the panel"))`},
	{name: "SubWindow", pkg: "ui", group: "Dialogs, messages and popups", page: "overlays.md#subwindow", about: "a second window", words: "window,sub window", make: "window"},
	{name: "Toaster", pkg: "widgets", group: "Dialogs, messages and popups", page: "overlays.md#toaster-and-usetoasts", about: "a frame in which messages appear", words: "toaster,toast,toasts,notifications,notification,messages", props: []prop{{"Children", "[]ui.Node", "what can show messages with widgets.UseToasts"}},
		code: `widgets.ToasterWithProps(widgets.ToasterProps{Placement: ui.PlaceBottomRight}, p.Children...)`},
	{name: "Tooltip", pkg: "widgets", group: "Dialogs, messages and popups", page: "overlays.md#tooltip", about: "an explanation while the pointer rests on something", words: "tooltip,tip,hint", code: `widgets.Tooltip("An explanation", ui.Text({{label}}))`},
	{name: "HoverCard", pkg: "widgets", group: "Dialogs, messages and popups", page: "overlays.md#hovercard", about: "more information while the pointer is on something", words: "hover card,preview card,card", code: `widgets.HoverCard(widgets.HoverCardProps{Child: ui.Text({{label}})}, widgets.Heading(4, {{label}}), widgets.Caption("More information"))`},
	{name: "Popover", pkg: "widgets", group: "Dialogs, messages and popups", page: "overlays.md#popover", about: "a button that opens a small area", words: "popover,popup,flyout",
		code: `widgets.Popover(widgets.PopoverProps{
	Trigger: func(toggle func()) ui.Node {
		return ui.ButtonWithProps(ui.ButtonProps{Text: {{label}}, Variant: ui.Outlined, OnClick: toggle})
	},
	Content: func(close func()) ui.Node {
		return ui.ColumnWithProps(ui.StackProps{Gap: 10}, ui.Text("The content"), ui.Button("Close", close))
	},
})`},
	{name: "Popup", pkg: "ui", group: "Dialogs, messages and popups", page: "overlays.md#popup", about: "anything above the other elements", words: "popup,pop up,overlay", open: true, code: `ui.Popup(ui.PopupProps{CSSClasses: []string{"card"}, Gap: 4, OnDismiss: p.OnClose}, ui.Text({{label}}))`},

	// Feedback
	{name: "Alert", pkg: "widgets", group: "Feedback", page: "feedback.md#alert", about: "a message in the page", words: "alert,message,warning,notice,banner,notification", events: []event{{"Close", "func()", "when the user closes it; stop rendering it then"}},
		code: `widgets.Alert(widgets.AlertProps{Tone: {{if has "error" "danger"}}widgets.Danger{{else if has "warning"}}widgets.Warning{{else if has "success"}}widgets.Success{{else}}widgets.Info{{end}}, Title: {{label}}, Text: "What has happened, and what to do.", OnClose: {{on "Close"}}})`},
	{name: "Badge", pkg: "widgets", group: "Feedback", page: "feedback.md#badge", about: "a word or number with a color", words: "badge,status,tag,pill", code: `widgets.Badge({{label}}, widgets.Primary)`},
	{name: "Chip", pkg: "widgets", group: "Feedback", page: "feedback.md#chip", about: "a badge that can be clicked or removed", words: "chip,tag,filter,pill", events: append(click("on a click"), event{"Remove", "func()", "on a click on the cross"}),
		code: `widgets.Chip(widgets.ChipProps{Text: {{label}}, OnClick: {{on "Click"}}, OnRemove: {{on "Remove"}}})`},
	{name: "EmptyState", pkg: "widgets", group: "Feedback", page: "feedback.md#emptystate", about: "what to show instead of an empty list", words: "empty state,empty,placeholder,no data", events: click("on a click on the button"),
		code: `widgets.EmptyState(widgets.EmptyStateProps{Icon: {{icon "Inbox"}}, Title: {{label}}, Text: "There is nothing here yet.", Action: ui.Button("Begin", {{on "Click"}})})`},
	{name: "ProgressBar", pkg: "widgets", group: "Feedback", page: "feedback.md#progressbar", about: "a bar that shows progress", words: "progress,progress bar,loading bar,bar", props: []prop{{"Value", "float64", "from 0 to 1"}}, code: `widgets.ProgressBar(widgets.ProgressBarProps{Value: p.Value})`},
	{name: "CircularProgress", pkg: "widgets", group: "Feedback", page: "feedback.md#circularprogress", about: "a ring that shows progress", words: "progress,progress ring,ring,progress circle", props: []prop{{"Value", "float64", "from 0 to 1"}}, code: `widgets.CircularProgress(p.Value, 64, ui.Text(fmt.Sprintf("%.0f %%", p.Value*100)))`},
	{name: "Spinner", pkg: "widgets", group: "Feedback", page: "feedback.md#spinner", about: "something is in progress", words: "spinner,loader,loading,busy", code: `ui.RowWithProps(ui.StackProps{Gap: 8, Align: ui.AlignCenter}, widgets.Spinner(20), ui.Text({{label}}))`},
	{name: "Skeleton", pkg: "widgets", group: "Feedback", page: "feedback.md#skeleton-and-skeletontext", about: "a gray area in the place of something that is loading", words: "skeleton,placeholder", code: `widgets.Skeleton(ui.Px(160), 20)`},
	{name: "SkeletonText", pkg: "widgets", group: "Feedback", page: "feedback.md#skeleton-and-skeletontext", about: "gray lines in the place of a text that is loading", words: "skeleton", code: `widgets.SkeletonText(3)`},
	{name: "Sparkline", pkg: "widgets", group: "Feedback", page: "feedback.md#sparkline", about: "a tiny chart", words: "sparkline,trend,chart", props: []prop{{"Values", "[]float64", "from left to right"}}, code: `widgets.Sparkline(p.Values, ui.Style{Width: ui.Px(120)})`},

	// Lists, trees and tables
	{name: "List", pkg: "widgets", group: "Lists, trees and tables", page: "collections.md#list", about: "a list whose rows can be selected", words: "list,items,rows", props: []prop{{"Items", "[]string", "one for each row"}},
		events: []event{{"Select", "func(string)", "when a row is selected"}, {"Open", "func(string)", "on Enter or a double click"}},
		code: `widgets.List(widgets.ListProps[string, string]{
	Items: p.Items, Key: func(s string) string { return s }, Row: func(s string) ui.Node { return ui.Text(s) },
	Mode: widgets.SelectOne, OnOpen: p.OnOpen, Style: ui.Style{Height: ui.Px(200)},
	OnSelect: func(s widgets.Selection[string]) {
		for _, key := range s.Keys() {
			{{call "Select" "key"}}
		}
	},
})`},
	{name: "Tree", pkg: "widgets", group: "Lists, trees and tables", page: "collections.md#tree", about: "a hierarchy whose branches open and close", words: "tree,tree view,hierarchy,outline", events: []event{{"Open", "func(string)", "on Enter or a double click; receives the key"}},
		setup: "children := map[string][]string{\"docs\": {\"docs/guide.md\"}, \"src\": {\"src/main.go\", \"src/app.go\"}} // your data\n",
		code: `widgets.Tree(widgets.TreeProps[string]{
	Roots: []string{"docs", "src"}, Children: func(key string) []string { return children[key] },
	Label: func(key string) string { return key[strings.LastIndex(key, "/")+1:] },
	Mode:  widgets.SelectOne, OnOpen: {{on "Open"}}, Style: ui.Style{Height: ui.Px(200)},
})`},
	{name: "Sortable", pkg: "widgets", group: "Lists, trees and tables", page: "collections.md#sortable", about: "items of any size that the user can drag into another order", words: "sortable,sortable list,board,kanban,kanban board,cards,column,drag and drop,list", events: []event{{"Order", "func(items []string)", "when the user has changed the order; receives all of them"}},
		setup: "items := ui.UseState(ctx, \"items\", []string{\"First\", \"Second\", \"Third\"}) // your data\n",
		code: `widgets.Sortable(widgets.SortableProps[string, string]{
	Items: items.Get(), Key: func(s string) string { return s },
	Item: func(s string) ui.Node { return widgets.Card(ui.Text(s)) },
	OnMove: func(from, to int) {
		items.Set(widgets.Move(items.Get(), from, to))
		{{call "Order" "items.Get()"}}
	},
})`},
	{name: "DataGrid", pkg: "widgets", group: "Lists, trees and tables", page: "collections.md#datagrid", about: "a table that sorts, filters and selects", words: "data grid,datagrid,table,data table,spreadsheet,grid", events: []event{{"Open", "func(row [2]string)", "on Enter or a double click on a row"}},
		setup: "rows := [][2]string{{open}}\"Ada Lovelace\", \"London\"}, {\"Grace Hopper\", \"New York\"{{close}} // your data; usually a type of your own\n",
		code: `widgets.DataGrid(widgets.DataGridProps[[2]string, string]{
	Rows: rows, Key: func(row [2]string) string { return row[0] },
	Columns: []widgets.Column[[2]string]{
		{Title: "Name", Value: func(row [2]string) string { return row[0] }},
		{Title: "City", Value: func(row [2]string) string { return row[1] }},
	},
	Mode: widgets.SelectOne, OnOpen: {{on "Open"}}, Style: ui.Style{Height: ui.Px(220)},
})`},
	{name: "ColumnMenu", pkg: "widgets", group: "Lists, trees and tables", page: "collections.md#columnmenu", about: "a button that shows and hides the columns of a DataGrid", words: "column menu", inline: true, code: `widgets.ColumnMenu(columns, layout.Bind())`},

	// Charts
	{name: "Chart", pkg: "charts", group: "Charts", page: "charts.md#chart", about: "a chart with lines, bars, areas or points", words: "chart,graph,plot,diagram,line chart,bar chart,area chart,scatter chart,line graph,bar graph", props: []prop{{"Labels", "[]string", "below the values"}, {"Values", "[]float64", "from left to right"}},
		events: []event{{"Select", "func(series, index int)", "on a click on a value"}},
		code: `charts.Chart(charts.ChartProps{
	Title: {{label}}, Labels: p.Labels, OnSelect: p.OnSelect, NoLegend: true, Style: ui.Style{Height: ui.Px(240)},
	Series: []charts.Series{{open}}Name: {{label}}, Kind: charts.{{if has "bar" "bars" "column"}}Bars{{else if has "area"}}Area{{else if has "scatter" "points"}}Points{{else}}Line{{end}}, Y: p.Values{{close}},
})`},
	{name: "Pie", pkg: "charts", group: "Charts", page: "charts.md#pie", about: "the parts of a whole", words: "pie,pie chart,donut,donut chart,ring chart,chart", events: []event{{"Select", "func(index int)", "on a click on a slice"}},
		code: `charts.Pie(charts.PieProps{Hole: {{if has "donut" "ring"}}0.6{{else}}0{{end}}, OnSelect: {{on "Select"}}, Slices: []charts.Slice{{open}}Label: "First", Value: 60}, {Label: "Second", Value: 40{{close}}})`},
	{name: "Heatmap", pkg: "charts", group: "Charts", page: "charts.md#heatmap", about: "a table of colors", words: "heatmap,heat map,chart,activity", events: []event{{"Select", "func(row, column int)", "on a click on a cell"}},
		code: `charts.Heatmap(charts.HeatmapProps{Rows: []string{"Mon", "Tue"}, Columns: []string{"9", "12", "15"}, Values: [][]float64{{open}}1, 4, 2}, {3, 5, 1{{close}}, Numbers: true, OnSelect: {{on "Select"}}, Style: ui.Style{Height: ui.Px(140)}})`},
	{name: "Gauge", pkg: "charts", group: "Charts", page: "charts.md#gauge", about: "a value between two limits", words: "gauge,meter,speedometer,dial,chart", props: []prop{{"Value", "float64", "from 0 to 100"}}, code: `charts.Gauge(charts.GaugeProps{Value: p.Value, Warning: 70, Danger: 90, Label: {{label}}})`},

	// Files and folders
	{name: "Explorer", pkg: "files", group: "Files and folders", page: "files.md#explorer", about: "the content of a folder", words: "explorer,file explorer,file browser,file manager,file list,files", events: []event{{"Open", "func(files.Entry)", "on Enter or a double click on a file"}},
		code: `files.Explorer(files.ExplorerProps{OnOpen: {{on "Open"}}, Style: ui.Style{Height: ui.Px(320)}})`},
	{name: "FolderTree", pkg: "files", group: "Files and folders", page: "files.md#foldertree", about: "folders as a tree", words: "folder tree,folders,directory tree,tree", value: "string", code: `files.FolderTree(files.FolderTreeProps{Value: p.Value, OnChange: p.OnChange, Style: ui.Style{Height: ui.Px(240)}})`},
	{name: "PathBreadcrumb", pkg: "files", group: "Files and folders", page: "files.md#pathbreadcrumb", about: "the way to a folder", words: "path,folder path,breadcrumb", props: []prop{{"Path", "string", "of the folder"}}, events: []event{{"Select", "func(folder string)", "on a click on a part of the path"}},
		setup: "visit := func(folder string) { {{call \"Select\" \"folder\"}} }\n", code: `files.PathBreadcrumb(p.Path, "/", visit)`},
	{name: "Preview", pkg: "files", group: "Files and folders", page: "files.md#preview", about: "the content of a file", words: "preview,file preview,viewer,file viewer", props: []prop{{"File", "files.Entry", "the file"}}, code: `files.Preview(p.File)`},
	{name: "FileDrop", pkg: "widgets", group: "Files and folders", page: "files.md#filedrop", about: "an area for files from the computer", words: "file drop,drop zone,dropzone,drop area,file upload,upload,uploader,file input,file picker,file chooser,import,attachments", events: []event{{"Files", "func(paths []string)", "when the user has dropped or chosen files"}},
		code: `widgets.FileDrop(widgets.FileDropProps{Text: "Drop files here, or click", Multiple: true, OnFiles: {{on "Files"}}})`},

	// Drawing
	{name: "Canvas", pkg: "ui", group: "Drawing", page: "drawing.md#canvas", about: "an area that you paint yourself", words: "canvas,drawing,painting,game,visualization,animation", events: []event{{"Click", "func(*ui.PointerEvent)", "on a click; e.X and e.Y are the position"}},
		code: `ui.Canvas(ui.BoxProps{OnClick: {{on "Click"}}, Style: ui.Style{Height: ui.Px(160)}}, func(c *ui.Painter) {
	c.Rect(ui.Rect{W: c.Width, H: c.Height}, 8, c.Token("surface"))
	c.Line(20, c.Height/2, c.Width-20, c.Height/2, 2, c.Token("primary"))
	c.Text(c.Width/2, 24, {{label}}, ui.TextOptions{Align: ui.AlignCenter})
})`},
}

// menuItems is code for the entries of a menu that report their label.
const menuItems = "item := func(label string) widgets.Command {\n\treturn widgets.Command{Label: label, Run: func() { {{call \"Select\" \"label\"}} }}\n}\n"
