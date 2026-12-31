Add-Type @"
using System; using System.Text; using System.Runtime.InteropServices;
public class W {
  [DllImport("user32.dll")] public static extern IntPtr GetForegroundWindow();
  [DllImport("user32.dll")] public static extern IntPtr GetTopWindow(IntPtr h);
  [DllImport("user32.dll")] public static extern IntPtr GetWindow(IntPtr h, uint c);
  [DllImport("user32.dll")] public static extern bool IsWindowVisible(IntPtr h);
  [DllImport("user32.dll")] public static extern int GetWindowLong(IntPtr h, int i);
  [DllImport("user32.dll", CharSet = CharSet.Unicode)] public static extern int GetWindowText(IntPtr h, StringBuilder s, int n);
  public static string Text(IntPtr h) { var s = new StringBuilder(200); GetWindowText(h, s, 200); return s.ToString(); }
}
"@
Write-Output ("focus: " + [W]::Text([W]::GetForegroundWindow()))
$h = [W]::GetTopWindow([IntPtr]::Zero); $all = @(); $top = $false
while ($h -ne [IntPtr]::Zero) {
  $t = [W]::Text($h)
  if ([W]::IsWindowVisible($h) -and $t -ne "") {
    $pinned = ([W]::GetWindowLong($h, -20) -band 8) -ne 0
    $all += $(if ($pinned) { "$t (pinned)" } else { $t })
  }
  $h = [W]::GetWindow($h, 2)
}
Write-Output ("front: " + ($all | Where-Object { $_ -notlike "*(pinned)" } | Select-Object -First 1))
Write-Output ("all from front to back: " + ($all -join " | "))
