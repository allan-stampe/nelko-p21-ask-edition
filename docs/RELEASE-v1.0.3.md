# NELKO P21 – ASK Edition v1.0.3 for Windows

Fixes a crash: v1.0.2 closed without any message when you pressed Connect and Windows could not open the selected COM port, for example because the Bluetooth adapter had dropped out.

- A failed connection now shows the reason in the status field, and you can try again.
- The port list no longer shows made-up ports (COM1–COM4) when Windows cannot list the real ones.
- COM10 and higher are passed to the serial library in the correct form.

The crash was reproduced on a Windows 11 PC against an unavailable P21 port (COM6). The corrected connection code reports the error on the same PC instead of crashing. Printing, label layout and saved labels are unchanged.

If Connect reports that the port was not found, unplug the Bluetooth adapter, plug it in again, turn on the printer and restart the program. Use the printer's **outgoing** Bluetooth COM port; the number differs from PC to PC.

Download the standalone Windows x64 EXE, or the ZIP with icon and documentation. SHA256SUMS.txt covers both. Original MIT license and Tyler C credits remain.

Your printer. Your labels. Your data.
No cloud. No account. Just print.
