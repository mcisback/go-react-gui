# Moves the mouse on Windows: mouse.ps1 drag x1 y1 x2 y2, or mouse.ps1 files x y file ...
Add-Type -ReferencedAssemblies System.Windows.Forms, System.Drawing @"
using System;
using System.Collections.Specialized;
using System.Drawing;
using System.Runtime.InteropServices;
using System.Threading;
using System.Windows.Forms;

public static class Mouse {
	[DllImport("user32.dll")] static extern void mouse_event(uint flags, int x, int y, uint data, UIntPtr extra);
	[DllImport("user32.dll")] static extern bool SetCursorPos(int x, int y);

	static void Move(int x, int y) {
		SetCursorPos(x, y);
		mouse_event(1, 0, 0, 0, UIntPtr.Zero);
		Thread.Sleep(50);
	}

	public static void Drag(int x1, int y1, int x2, int y2) {
		Move(x1, y1);
		Thread.Sleep(200);
		mouse_event(2, 0, 0, 0, UIntPtr.Zero);
		Thread.Sleep(200);
		for (int i = 1; i <= 12; i++) Move(x1 + (x2 - x1) * i / 12, y1 + (y2 - y1) * i / 12);
		Thread.Sleep(400);
		mouse_event(4, 0, 0, 0, UIntPtr.Zero);
	}

	public static string Files(int x, int y, string[] files) {
		string result = "not started";
		Form form = new Form();
		form.FormBorderStyle = FormBorderStyle.None;
		form.StartPosition = FormStartPosition.Manual;
		form.Location = new Point(0, 0);
		form.Size = new Size(80, 40);
		form.TopMost = true;
		form.MouseDown += delegate {
			StringCollection list = new StringCollection();
			list.AddRange(files);
			DataObject data = new DataObject();
			data.SetFileDropList(list);
			result = form.DoDragDrop(data, DragDropEffects.Copy).ToString();
			form.Close();
		};
		form.Shown += delegate {
			Thread t = new Thread(delegate() { Thread.Sleep(800); Drag(40, 20, x, y); });
			t.IsBackground = true;
			t.Start();
		};
		System.Windows.Forms.Timer limit = new System.Windows.Forms.Timer();
		limit.Interval = 15000;
		limit.Tick += delegate { form.Close(); };
		limit.Start();
		Application.Run(form);
		return result;
	}
}
"@
if ($args[0] -eq "drag") {
	[Mouse]::Drag([int]$args[1], [int]$args[2], [int]$args[3], [int]$args[4])
} else {
	Write-Output ("the other application: " + [Mouse]::Files([int]$args[1], [int]$args[2], [string[]]$args[3..($args.Length - 1)]))
}
