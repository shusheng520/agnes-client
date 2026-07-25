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

    return (
        <div className="page">
            <h1 className="page-title">诊断</h1>

            <div className="section">
                <h2 className="section-title">自定义路径</h2>
                <div className="path-selector">
                    <input
                        type="text"
                        value={customPath}
                        onChange={e => setCustomPath(e.target.value)}
                        placeholder="留空则使用默认路径 (%APPDATA%\\AgnesCode)"
                    />
                    <button className="btn btn-secondary" onClick={browseDir}>浏览</button>
                </div>
            </div>

            <div className="section">
                <div className="section-header">
                    <h2 className="section-title">自检测试</h2>
                    <button className="btn btn-primary" onClick={runChecks} disabled={checking}>
                        {checking ? '检测中...' : '开始检测'}
                    </button>
                </div>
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
                {probeResults && (
                    <div className="probe-table">
                        <div className="probe-header">
                            <span className="probe-col-model">模型</span>
                            <span className="probe-col-status">状态</span>
                            <span className="probe-col-latency">延迟</span>
                            <span className="probe-col-response">响应</span>
                        </div>
                        {probeResults.map((r, i) => (
                            <div key={i} className={`probe-row probe-${r.status}`}>
                                <span className="probe-col-model">{r.model}</span>
                                <span className="probe-col-status">
                                    {r.status === 'success' ? '✓ 可用' : r.status === 'skip' ? '⊘ 跳过' : '✗ 失败'}
                                </span>
                                <span className="probe-col-latency">{r.latency || '-'}</span>
                                <span className="probe-col-response">{r.response || r.error || '-'}</span>
                            </div>
                        ))}
                    </div>
                )}
            </div>
        </div>
    );
}
