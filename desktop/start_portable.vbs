Set fso = CreateObject("Scripting.FileSystemObject")
Set shell = CreateObject("WScript.Shell")
desktopDir = fso.GetParentFolderName(WScript.ScriptFullName)
rootDir = fso.GetParentFolderName(desktopDir)
htmlPath = rootDir & "\index.html"
fileUrl = "file:///" & Replace(htmlPath, "\", "/")

Dim browsers(3)
browsers(0) = "C:\Program Files (x86)\Microsoft\Edge\Application\msedge.exe"
browsers(1) = "C:\Program Files\Microsoft\Edge\Application\msedge.exe"
browsers(2) = "C:\Program Files\Google\Chrome\Application\chrome.exe"
browsers(3) = "C:\Program Files (x86)\Google\Chrome\Application\chrome.exe"

browser = ""
For i = 0 To 3
    If fso.FileExists(browsers(i)) Then
        browser = browsers(i)
        Exit For
    End If
Next

If browser <> "" Then
    shell.Run """" & browser & """ --app=""" & fileUrl & """ --window-size=1280,840", 1, False
Else
    shell.Run """" & htmlPath & """", 1, False
End If
