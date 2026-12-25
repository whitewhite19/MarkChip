Set fso = CreateObject("Scripting.FileSystemObject")
Set shell = CreateObject("WScript.Shell")
desktopDir = fso.GetParentFolderName(WScript.ScriptFullName)
rootDir = fso.GetParentFolderName(desktopDir)
scriptPath = desktopDir & "\server.py"
shell.CurrentDirectory = rootDir
shell.Run "pythonw.exe """ & scriptPath & """", 0, False
