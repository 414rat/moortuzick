' Regenerate the bundled Russian interjections using Windows SAPI and Irina.
' Usage: cscript //Nologo internal\assets\audio\generate_brute_voices.vbs internal\assets\audio
' The game embeds the resulting WAV files and does not require SAPI at runtime.
Option Explicit

Dim voice, token, stream, words, names, i, outputPath, foundRussian
Set voice = CreateObject("SAPI.SpVoice")
foundRussian = False
For Each token In voice.GetVoices("Language=419")
    Set voice.Voice = token
    foundRussian = True
    Exit For
Next
If Not foundRussian Then
    WScript.Echo "A Russian SAPI voice is required to regenerate these assets."
    WScript.Quit 1
End If
voice.Rate = 1
voice.Volume = 100
words = Array(ChrW(&H43E) & ChrW(&H445), ChrW(&H443) & ChrW(&H445))
names = Array("brute_oh.wav", "brute_uh.wav")
For i = 0 To 1
    outputPath = WScript.Arguments(0) & "\" & names(i)
    Set stream = CreateObject("SAPI.SpFileStream")
    stream.Format.Type = 22
    stream.Open outputPath, 3, False
    Set voice.AudioOutputStream = stream
    voice.Speak "<pitch absmiddle='-10'>" & words(i) & "!</pitch>", 8
    stream.Close
    WScript.Echo outputPath
Next
