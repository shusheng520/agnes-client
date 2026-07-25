import { useEffect, useRef } from 'react';
import { GetLogs, ClearLogs } from '../../wailsjs/go/main/App';

interface LogEntry {
    time: string;
    level: string;
    message: string;
}

interface Props {
    logs: LogEntry[];
    setLogs: (fn: (prev: LogEntry[]) => LogEntry[]) => void;
}

export default function LogViewer({ logs, setLogs }: Props) {
    const logRef = useRef<HTMLDivElement>(null);

    useEffect(() => {
        GetLogs().then((entries: LogEntry[]) => {
            if (entries.length > 0) setLogs(() => entries);
        }).catch(() => {});
    }, []);

    useEffect(() => {
        if (logRef.current) {
            logRef.current.scrollTop = logRef.current.scrollHeight;
        }
    }, [logs]);

    async function clear() {
        await ClearLogs();
        setLogs(() => []);
    }

    function levelClass(level: string) {
        switch (level) {
            case 'ERROR': return 'log-error';
            case 'WARN': return 'log-warn';
            default: return 'log-info';
        }
    }

    return (
        <div className="page log-page">
            <div className="page-header">
                <h1 className="page-title">日志</h1>
                <button className="btn btn-secondary" onClick={clear}>清空</button>
            </div>
            <div className="log-container" ref={logRef}>
                {logs.length === 0 && (
                    <div className="log-empty">暂无日志</div>
                )}
                {logs.map((entry, i) => (
                    <div key={i} className={`log-line ${levelClass(entry.level)}`}>
                        <span className="log-time">{entry.time}</span>
                        <span className={`log-level log-level-${entry.level.toLowerCase()}`}>{entry.level}</span>
                        <span className="log-msg">{entry.message}</span>
                    </div>
                ))}
            </div>
        </div>
    );
}
