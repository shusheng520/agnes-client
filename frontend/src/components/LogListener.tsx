import { useEffect } from 'react';

interface LogEntry {
    time: string;
    level: string;
    message: string;
}

interface Props {
    onLog: (entry: LogEntry) => void;
}

declare global {
    interface Window {
        go: any;
        runtime: any;
    }
}

export function LogListener({ onLog }: Props) {
    useEffect(() => {
        const remove = window.runtime?.EventsOn('log-entry', (entry: LogEntry) => {
            onLog(entry);
        });
        return () => {
            if (remove) remove();
        };
    }, []);
    return null;
}
