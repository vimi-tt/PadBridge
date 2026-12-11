PLACEHOLDER - Replace with real xinput1_3.dll (64-bit)

Download the official x360ce release from:
https://github.com/x360ce/x360ce/releases

Extract the 64-bit xinput1_3.dll from the x64 folder and place it here as:
assets/x64/xinput1_3.dll

The file must be a valid 64-bit PE DLL that implements XInput 1.3 API
(wraps to xinput1_4 or XInput 1.4, or uses SDL2/GameInput backend).

Recommended: Use the x360ce "xinput1_3.dll" from the official releases,
which is a mature open-source XInput-to-DirectInput wrapper.