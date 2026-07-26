import { useEffect, useRef, useState, useMemo } from 'react';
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

type Filter = 'ALL' | 'INFO' | 'WARN' | 'ERROR';

export default function LogViewer({ logs, setLogs }: Props) {
    const logRef = useRef<HTMLDivElement>(null);
    const [filter, setFilter] = useState<Filter>('ALL');
    const [query, setQuery] = useState('');

    useEffect(() => {
        GetLogs().then((entries: LogEntry[]) => {
            if (entries.length > 0) setLogs(() => entries);
        }).catch(() => {});
    }, []);

    const counts = useMemo(() => ({
        ALL: logs.length,
        INFO: logs.filter(l => l.level === 'INFO').length,
        WARN: logs.filter(l => l.level === 'WARN').length,
        ERROR: logs.filter(l => l.level === 'ERROR').length,
    }), [logs]);

    const filtered = useMemo(() => {
        const q = query.trim().toLowerCase();
        return logs.filter(l =>
            (filter === 'ALL' || l.level === filter) &&
            (!q || l.message.toLowerCase().includes(q))
        );
    }, [logs, filter, query]);

    useEffect(() => {
        if (logRef.current) {
            logRef.current.scrollTop = logRef.current.scrollHeight;
        }
    }, [filtered]);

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

    const chips: { key: Filter; label: string }[] = [
        { key: 'ALL', label: '全部' },
        { key: 'INFO', label: 'INFO' },
        { key: 'WARN', label: 'WARN' },
        { key: 'ERROR', label: 'ERROR' },
    ];

    return (
        <div className="page log-page">
            <div className="page-header">
                <h1 className="page-title">日志</h1>
                <div className="page-actions">
                    <input
                        className="log-search"
                        type="text"
                        placeholder="搜索日志..."
                        value={query}
                        onChange={e => setQuery(e.target.value)}
                    />
                    <button className="btn btn-secondary" onClick={clear}>清空</button>
                </div>
            </div>

            <div className="chip-row" style={{ marginBottom: 12 }}>
                {chips.map(c => (
                    <button
                        key={c.key}
                        className={`filter-chip ${filter === c.key ? 'active' : ''}`}
                        onClick={() => setFilter(c.key)}
                    >
                        {c.key === 'ERROR' && <span className="sc-dot fail" />}
                        {c.key === 'WARN' && <span className="sc-dot warn" />}
                        {c.key === 'INFO' && <span className="sc-dot total" />}
                        {c.label}
                        <span className="fc-count">{counts[c.key]}</span>
                    </button>
                ))}
            </div>

            <div className="log-container" ref={logRef}>
                {logs.length === 0 && (
                    <div className="log-empty">暂无日志</div>
                )}
                {logs.length > 0 && filtered.length === 0 && (
                    <div className="log-empty">没有匹配的日志</div>
                )}
                {filtered.map((entry, i) => (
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
