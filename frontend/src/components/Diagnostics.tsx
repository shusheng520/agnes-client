import { useState } from 'react';
import { RunDiagnostics, ProbeModels, SelectDirectory } from '../../wailsjs/go/main/App';

interface CheckResult {
    name: string;
    status: string;
    message: string;
}

interface ProbeResult {
    model: string;
    status: string;
    latency: string;
    response: string;
    error: string;
}

// Parse "342ms" / "1.24s" → milliseconds for the latency bar. Returns null if unparseable.
function latencyMs(s: string): number | null {
    if (!s) return null;
    const m = s.match(/^([\d.]+)\s*(ms|s)$/);
    if (!m) return null;
    const v = parseFloat(m[1]);
    return m[2] === 's' ? v * 1000 : v;
}

export default function DiagnosticsPage() {
    const [customPath, setCustomPath] = useState('');
    const [checks, setChecks] = useState<CheckResult[] | null>(null);
    const [checking, setChecking] = useState(false);
    const [probeResults, setProbeResults] = useState<ProbeResult[] | null>(null);
    const [probing, setProbing] = useState(false);

    async function runChecks() {
        setChecking(true);
        setChecks(null);
        try {
            const results = await RunDiagnostics(customPath);
            setChecks(results);
        } catch (e: any) {
            setChecks([{ name: '诊断失败', status: 'fail', message: e.message }]);
        } finally {
            setChecking(false);
        }
    }

    async function runProbe() {
        setProbing(true);
        setProbeResults(null);
        try {
            const results = await ProbeModels();
            setProbeResults(results);
        } catch (e: any) {
            setProbeResults([{ model: '探测失败', status: 'fail', error: e.message, latency: '', response: '' }]);
        } finally {
            setProbing(false);
        }
    }

    async function browseDir() {
        const dir = await SelectDirectory();
        if (dir) setCustomPath(dir);
    }

    const summary = checks ? {
        pass: checks.filter(c => c.status === 'pass').length,
        warn: checks.filter(c => c.status === 'warn').length,
        fail: checks.filter(c => c.status === 'fail').length,
    } : null;

    const probeSummary = probeResults ? {
        ok: probeResults.filter(r => r.status === 'success').length,
        skip: probeResults.filter(r => r.status === 'skip').length,
        fail: probeResults.filter(r => r.status === 'fail').length,
    } : null;

    // Max latency for relative bar scaling
    const maxLat = probeResults
        ? Math.max(1, ...probeResults.map(r => latencyMs(r.latency) || 0))
        : 1;

    return (
        <div className="page">
            <h1 className="page-title">诊断</h1>

            <div className="panel">
                <div className="panel-head">
                    <span className="panel-head-title">自定义路径</span>
                    <span className="panel-head-spacer" />
                    <span className="badge badge-neutral">可选</span>
                </div>
                <div className="panel-body">
                    <div className="path-selector">
                        <input
                            type="text"
                            value={customPath}
                            onChange={e => setCustomPath(e.target.value)}
                            placeholder="留空则使用默认路径 (%APPDATA%\AgnesCode)"
                        />
                        <button className="btn btn-secondary" onClick={browseDir}>浏览</button>
                    </div>
                </div>
            </div>

            <div className="section">
                <div className="section-header">
                    <h2 className="section-title">自检测试</h2>
                    <button className="btn btn-primary" onClick={runChecks} disabled={checking}>
                        {checking ? '检测中...' : '开始检测'}
                    </button>
                </div>

                {summary && (
                    <div className="summary-bar">
                        <div className="summary-chip total">
                            <span className="sc-dot total" />
                            <div><div className="sc-num">{checks!.length}</div><div className="sc-label">总计</div></div>
                        </div>
                        <div className="summary-chip ok">
                            <span className="sc-dot ok" />
                            <div><div className="sc-num">{summary.pass}</div><div className="sc-label">通过</div></div>
                        </div>
                        <div className="summary-chip warn">
                            <span className="sc-dot warn" />
                            <div><div className="sc-num">{summary.warn}</div><div className="sc-label">警告</div></div>
                        </div>
                        <div className="summary-chip fail">
                            <span className="sc-dot fail" />
                            <div><div className="sc-num">{summary.fail}</div><div className="sc-label">失败</div></div>
                        </div>
                    </div>
                )}

                {checks && (
                    <div className="checks-list">
                        {checks.map((c, i) => (
                            <div key={i} className={`check-item check-${c.status}`}>
                                <span className="check-icon">
                                    {c.status === 'pass' ? '✓' : c.status === 'fail' ? '✗' : '⚠'}
                                </span>
                                <div className="check-body">
                                    <div className="check-name">{c.name}</div>
                                    <div className="check-message">{c.message}</div>
                                </div>
                            </div>
                        ))}
                    </div>
                )}
            </div>

            <div className="section">
                <div className="section-header">
                    <h2 className="section-title">模型探测</h2>
                    <button className="btn btn-primary" onClick={runProbe} disabled={probing}>
                        {probing ? '探测中...' : '探测模型'}
                    </button>
                </div>

                {probeSummary && (
                    <div className="summary-bar">
                        <div className="summary-chip total">
                            <span className="sc-dot total" />
                            <div><div className="sc-num">{probeResults!.length}</div><div className="sc-label">模型</div></div>
                        </div>
                        <div className="summary-chip ok">
                            <span className="sc-dot ok" />
                            <div><div className="sc-num">{probeSummary.ok}</div><div className="sc-label">可用</div></div>
                        </div>
                        <div className="summary-chip warn">
                            <span className="sc-dot warn" />
                            <div><div className="sc-num">{probeSummary.skip}</div><div className="sc-label">跳过</div></div>
                        </div>
                        <div className="summary-chip fail">
                            <span className="sc-dot fail" />
                            <div><div className="sc-num">{probeSummary.fail}</div><div className="sc-label">失败</div></div>
                        </div>
                    </div>
                )}

                {probeResults && (
                    <div className="probe-table">
                        <div className="probe-header">
                            <span className="probe-col-model">模型</span>
                            <span className="probe-col-status">状态</span>
                            <span className="probe-col-latency">延迟</span>
                            <span className="probe-col-response">响应</span>
                        </div>
                        {probeResults.map((r, i) => {
                            const ms = latencyMs(r.latency);
                            const pct = ms !== null ? Math.max(6, (ms / maxLat) * 100) : 0;
                            return (
                                <div key={i} className={`probe-row probe-${r.status}`}>
                                    <span className="probe-col-model probe-model-name">{r.model}</span>
                                    <span className="probe-col-status">
                                        <span className="probe-status-badge">
                                            <span className="ps-dot" />
                                            {r.status === 'success' ? '可用' : r.status === 'skip' ? '跳过' : '失败'}
                                        </span>
                                    </span>
                                    <span className="probe-col-latency">
                                        {ms !== null ? (
                                            <span className="latency-cell">
                                                <span className="latency-bar-track">
                                                    <span className={`latency-bar-fill ${ms > 3000 ? 'slow' : ''}`} style={{ width: `${pct}%` }} />
                                                </span>
                                                <span style={{ fontVariantNumeric: 'tabular-nums', color: 'var(--muted)' }}>{r.latency}</span>
                                            </span>
                                        ) : '-'}
                                    </span>
                                    <span className="probe-col-response" title={r.response || r.error}>{r.response || r.error || '-'}</span>
                                </div>
                            );
                        })}
                    </div>
                )}
            </div>
        </div>
    );
}
