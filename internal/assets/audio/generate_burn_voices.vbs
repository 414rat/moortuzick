' Regenerate the bundled Russian interjections using Windows SAPI and Irina.
' Usage: cscript //Nologo internal\assets\audio\generate_burn_voices.vbs internal\assets\audio
' The game embeds the resulting WAV files and does not require SAPI at runtime.
Option Explicit

Dim voice, token, stream, words, names, pitches, rates, i, outputPath, foundRussian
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
voice.Volume = 100
words = Array( _
    ChrW(&H430) & ChrW(&H439), _
    ChrW(&H43E) & ChrW(&H439), _
    ChrW(&H443) & ChrW(&H439), _
    ChrW(&H430) & ChrW(&H445), _
    ChrW(&H438) & "-" & ChrW(&H438) & "-" & ChrW(&H438) & "-" & ChrW(&H438) & "-" & ChrW(&H438), _
    ChrW(&H43E) & ChrW(&H445), _
    ChrW(&H443) & ChrW(&H445))
names = Array("ordinary_ai.wav", "ordinary_oi.wav", "ordinary_ui.wav", _
    "runner_ah.wav", "runner_scream.wav", "brute_oh.wav", "brute_uh.wav")
pitches = Array(5, 5, 5, 10, 10, -10, -10)
rates = Array(1, 1, 1, 2, -4, 1, 1)
For i = 0 To UBound(words)
    outputPath = WScript.Arguments(0) & "\" & names(i)
    Set stream = CreateObject("SAPI.SpFileStream")
    stream.Format.Type = 22
    stream.Open outputPath, 3, False
    Set voice.AudioOutputStream = stream
    voice.Rate = rates(i)
    voice.Speak "<pitch absmiddle='" & pitches(i) & "'>" & words(i) & "!</pitch>", 8
    stream.Close
    WScript.Echo outputPath
Next
