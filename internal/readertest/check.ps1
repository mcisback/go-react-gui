# Reads the window of readertest through UI Automation, as Narrator and NVDA do, and uses it. See check.sh.
param([string]$out)
Add-Type -AssemblyName UIAutomationClient, UIAutomationTypes
$A = [System.Windows.Automation.AutomationElement]
$T = [System.Windows.Automation.ControlType]
$script:status = 0

function Check($what, $ok, $more = "") {
	if ($ok) { Write-Host "PASS: $what" } else { Write-Host "FAIL: $what $more"; $script:status = 1 }
}
function Until($seconds, [scriptblock]$fn) {
	$end = (Get-Date).AddSeconds($seconds)
	while ($true) {
		try { $v = & $fn } catch { $v = $null }
		if ($v -or (Get-Date) -gt $end) { return $v }
		Start-Sleep -Milliseconds 100
	}
}
function Window { $A::RootElement.FindFirst("Children", (New-Object System.Windows.Automation.PropertyCondition($A::NameProperty, "Reader test"))) }
function Find($name, $type) {
	$w = Window
	if (-not $w) { return $null }
	$is = New-Object System.Windows.Automation.AndCondition((New-Object System.Windows.Automation.PropertyCondition($A::NameProperty, $name)), (New-Object System.Windows.Automation.PropertyCondition($A::ControlTypeProperty, $type)))
	$w.FindFirst("Descendants", $is)
}
function Pattern($e, $p) { $e.GetCurrentPattern($p::Pattern) }
function Said($line) { Until 8 { (Get-Content $out) -contains $line } }
$Invoke = [System.Windows.Automation.InvokePattern]
$Toggle = [System.Windows.Automation.TogglePattern]
$Value = [System.Windows.Automation.ValuePattern]
$Range = [System.Windows.Automation.RangeValuePattern]
$Text = [System.Windows.Automation.TextPattern]
$Expand = [System.Windows.Automation.ExpandCollapsePattern]
$Selection = [System.Windows.Automation.SelectionItemPattern]

$save = Until 30 { Find "Save" $T::Button }
Check "the window is there" $save
if (-not $save) { exit 1 }
foreach ($e in (Window).FindAll("Descendants", [System.Windows.Automation.Condition]::TrueCondition)) {
	$names = ($e.GetSupportedPatterns() | ForEach-Object { $_.ProgrammaticName -replace "PatternIdentifiers.Pattern", "" }) -join ","
	Write-Host "    $($e.Current.ControlType.ProgrammaticName) '$($e.Current.Name)' $names"
}

(Pattern $save $Invoke).Invoke()
Check "a button is clicked" (Said "clicked: 1")
Check "a text that changed" (Until 8 { Find "Clicked 1 times" $T::Text })

$name = Find "Name" $T::Edit
$content = (Pattern $name $Text).DocumentRange.GetText(-1)
Check "the content of a field" ($content -eq "Ada Lovelace") $content
(Pattern $name $Value).SetValue("Grace")
Check "it is replaced" (Said "name: Grace")
$secret = Find "Password" $T::Edit
Check "a password is not read" ($secret -and $secret.Current.IsPassword)

$agree = Find "Agree" $T::CheckBox
Check "a checkbox is off" ((Pattern $agree $Toggle).Current.ToggleState -eq "Off")
(Pattern $agree $Toggle).Toggle()
Check "it is turned on" (Said "agree: true")
Check "and says so" (Until 8 { (Pattern (Find "Agree" $T::CheckBox) $Toggle).Current.ToggleState -eq "On" })

$volume = (Pattern (Find "Volume" $T::Slider) $Range).Current
Check "a slider" ($volume.Minimum -eq 0 -and $volume.Value -eq 30 -and $volume.Maximum -eq 100) $volume.Value

$fruit = Find "Fruit" $T::ComboBox
$open = $null
if ($fruit.TryGetCurrentPattern($Expand::Pattern, [ref]$open)) { $open.Expand() } else { (Pattern $fruit $Invoke).Invoke() }
$cherry = Until 8 { Find "Cherry" $T::ListItem }
Check "a list opens" $cherry
Check "the keyboard is at the chosen option" (Until 8 { $A::FocusedElement.Current.Name -eq "Apple" }) $A::FocusedElement.Current.Name
if ($cherry) {
	$p = $null
	if ($cherry.TryGetCurrentPattern($Invoke::Pattern, [ref]$p)) { $p.Invoke() } else { (Pattern $cherry $Selection).Select() }
	Check "one of them is chosen" (Said "fruit: Cherry")
}
exit $script:status
