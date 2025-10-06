#!/usr/bin/php
<?php

declare(ticks = 1);

class DigitalRain {
    private $lines;
    private $columns;
    private $symbols = '3e456tgh:bxdrpcqazwsui1,kfv2^-jn]/m789ol.;_0!yABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789@#$%&*';
    private $colors = [
        '102;255;102',
        '255;176;0',  
        '169;169;169'
    ];
    private $drops = [];

    public function __construct() {
        $this->initTerm();
        $this->setupSignalHandlers();

    }

    private function initTerm() {
        echo "\e[?1049h\e[2J\e[?25l";
        $this->updateTerminalSize();
        system('stty -echo');
    }

    private function updateTerminalSize() {
        $size = explode(' ', trim(shell_exec('stty size')));
        $this->lines = intval($size[0]);
        $this->columns = intval($size[1]);
    }

    private function deinitTerm() {
        echo "\e[?1049l\e[?25h";
        system('stty echo');
    }

    private function printTo($char, $row, $col, $color, $bold = 2) {
        printf("\e[%d;%dH\e[%d;38;2;%sm%s\e[m", $row, $col, $bold, $color, $char);
    }

    private function setupSignalHandlers() {
        if (!extension_loaded('pcntl')) {
            echo "Warning: pcntl extension not loaded. Signal handling disabled.\n";
            return;
        }
        
        pcntl_signal(SIGWINCH, [$this, 'handleResize']);
        pcntl_signal(SIGINT, [$this, 'handleInterrupt']);
        pcntl_signal(SIGTERM, [$this, 'handleInterrupt']);
        register_shutdown_function([$this, 'deinitTerm']);
    }

    public function handleResize() {
        $this->initTerm();
    }

    public function handleInterrupt() {
        $this->deinitTerm();
        exit(0);
    }

    private function createDrop() {
        return [
            'start' => rand(0, intval($this->lines / 9)),
            'col' => rand(1, $this->columns),
            'length' => rand(2, intval($this->lines / 2) + 2),
            'speed' => rand(1, 9),
            'dimmed' => rand(0, 3) > 0,
            'color' => $this->colors[array_rand($this->colors)],
            'position' => 0,
            'lastUpdate' => microtime(true),
            'active' => true
        ];
    }

    private function updateDrop(&$drop) {
        $now = microtime(true);
        $timeDelta = $now - $drop['lastUpdate'];
        if ($timeDelta >= ($drop['speed'] * 0.1)) {
            $drop['position']++;
            $drop['lastUpdate'] = $now;
            
            $currentRow = $drop['start'] + $drop['position'];
            if ($currentRow > $this->lines + $drop['length']) {
                $drop['active'] = false;
                return;
            }
            
            $symbol = $this->symbols[rand(0, strlen($this->symbols) - 1)];
            if ($currentRow <= $this->lines && !$drop['dimmed']) {
                $this->printTo($symbol, $currentRow, $drop['col'], $drop['color'], 1);
            }
            if ($currentRow > $drop['start'] && ($currentRow - 1) <= $this->lines) {
                $this->printTo($symbol, $currentRow - 1, $drop['col'], $drop['color']);
            }
            $clearRow = $currentRow - $drop['length'];
            if ($clearRow > 0 && $clearRow <= $this->lines) {
                printf("\e[%d;%dH\e[m ", $clearRow, $drop['col']);
            }
        }
    }

    public function run() {
        $lastDropTime = microtime(true);
        
        while (true) {
            if (extension_loaded('pcntl')) {
                pcntl_signal_dispatch();
            }
            
            $now = microtime(true);
            
            if ($now - $lastDropTime >= 0.1) {
                $this->drops[] = $this->createDrop();
                $lastDropTime = $now;
            }
            
            foreach ($this->drops as $key => &$drop) {
                if ($drop['active']) {
                    $this->updateDrop($drop);
                } else {
                    unset($this->drops[$key]);
                }
            }
            
            if (count($this->drops) > 100) {
                $this->drops = array_slice($this->drops, -50, 50, true);
            }
            
            usleep(10000); 
        }
    }
}

$rain = new DigitalRain();
$rain->run();
