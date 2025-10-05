#!/usr/bin/python3

import sys
import os
import time
import random
import threading
import shutil
import signal
import atexit


symbols = 'ｱｲｳｴｵｶｷｸｹｺｻｼｽｾｿﾀﾁﾂﾃﾄナニヌネノハヒフヘホマミムメモヤユヨラリルレロワヲンABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789@#$%&*'
colors = ['102;255;102', '255;176;0', '169;169;169']


def init_term():
    # Switch to the alternate screen, clear, and hide the cursor.
    sys.stdout.write("\033[?1049h\033[2J\033[?25l")
    sys.stdout.flush()


def deinit_term():
    sys.stdout.write("\033[?1049l\033[?25h")
    sys.stdout.flush()

def signal_handler(sig, frame):
    sys.exit(0)

atexit.register(deinit_term)
signal.signal(signal.SIGINT, signal_handler)


def print_to(text, row, col, color, brightness=2):
    # Print text at row, col with given brightness and 24-bit color.
    sys.stdout.write(f"\033[{row};{col}H\033[{brightness};38;2;{color}m{text}\033[m")
    sys.stdout.flush()


def rain(symbols):
    size = shutil.get_terminal_size((80, 24))
    LINES, COLUMNS = size.lines, size.columns

    # Random initial positions and attributes
    dropStart = random.randint(0, LINES // 9)
    dropCol = random.randint(1, COLUMNS)
    dropLen = random.randint(2, (LINES // 2) + 1)
    dropSpeed = random.randint(5, 9)
    dropColDim = random.randint(0, 3)
    color = random.choice(colors)
    
    for i in range(dropStart, LINES + dropLen + 1):
        symbol = random.choice(symbols)
        if dropColDim == 0:
            # Dim the symbol with lower brightness.
            print_to(symbol, i, dropCol, color, brightness=1)
        if i > dropStart:
            print_to(symbol, i - 1, dropCol, color, brightness=2)
        if i > dropLen:
            # Erase the symbol at the tail.
            sys.stdout.write(f"\033[{i-dropLen};{dropCol}H\033[m ")
            sys.stdout.flush()
        time.sleep(float(f"0.{dropSpeed}"))


def main():
    init_term()
    while True:
        threading.Thread(target=rain, args=(symbols,), daemon=True).start()
        time.sleep(0.1)


if __name__ == "__main__":
    main()
