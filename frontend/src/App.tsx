import { Component, ErrorInfo, ReactNode, useState, useEffect, useCallback } from 'react';
import { RefreshSession, StartLogin, CancelLogin, GetAuthStatus, Logout } from '../wailsjs/go/main/App';
import { EventsOn, EventsOff } from '../wailsjs/runtime';
import { main } from '../wailsjs/go/models';
import { LogListener } from './components/LogListener';
import Sidebar from './components/Sidebar';
import Dashboard from './components/Dashboard';
import Chat from './components/Chat';
import Diagnostics from './components/Diagnostics';
import LogViewer from './components/LogViewer';
import Settings from './components/Settings';
import AccountPool from './components/AccountPool';
import RegisterPage from './components/Register';
import MonitorPage from './components/Monitor';
import './App.css';

export type Page = 'dashboard' | 'chat' | 'diagnostics' | 'logs' | 'settings' | 'accounts' | 'register' | 'monitor';

interface LogEntry {
    time: string;
    level: string;
    message: string;
}

class ErrorBoundary extends Component<{ children: ReactNode }, { error: Error | null }> {
    constructor(props: { children: ReactNode }) {
        super(props);
        this.state = { error: null };
    }
    static getDerivedStateFromError(error: Error) {
        return { error };
    }
    componentDidCatch(error: Error, info: ErrorInfo) {
        console.error('ErrorBoundary caught:', error, info);
    }
    render() {
        if (this.state.error) {
            return (
                <div className="page" style={{ padding: 40 }}>
                    <h1 style={{ color: '#ef4444', marginBottom: 16 }}>组件崩溃了</h1>
                    <pre style={{
                        background: '#1e1e2e', color: '#f87171', padding: 16, borderRadius: 8,
                        overflow: 'auto', maxHeight: '60vh', fontSize: 13, whiteSpace: 'pre-wrap',
                    }}>
                        {this.state.error.message}
                        {'\n\n'}
                        {this.state.error.stack}
                    </pre>
                    <button className="btn btn-primary" style={{ marginTop: 16 }}
                        onClick={() => this.setState({ error: null })}>
                        重试
                    </button>
                </div>
            );
        }
        return this.props.children;
    }
}

function App() {
    const [page, setPage] = useState<Page>('dashboard');
    const [session, setSession] = useState<main.SessionInfo | null>(null);
    const [loading, setLoading] = useState(true);
    const [error, setError] = useState('');
    const [loginInProgress, setLoginInProgress] = useState(false);
    const [logs, setLogs] = useState<LogEntry[]>([]);

    useEffect(() => {
        init();
    }, []);

    useEffect(() => {
        const handler = (result: any) => {
            setLoginInProgress(false);
            if (result.success) {
                setSession({
                    userId: result.user?.id || '',
                    username: result.user?.username || '',
                    email: result.user?.email || '',
                    apiBaseUrl: result.apiBaseUrl || '',
                });
                setError('');
            } else {
                setError(result.error || '登录失败');
            }
        };
        EventsOn('login-result', handler);
        return () => { EventsOff('login-result'); };
    }, []);

    async function init() {
        try {
            const s = await RefreshSession();
            setSession(s);
        } catch (e: any) {
            setError(e.message || '连接失败');
        } finally {
            setLoading(false);
        }
    }

    const handleLogin = useCallback(async () => {
        setLoginInProgress(true);
        setError('');
        try {
            await StartLogin();
        } catch (e: any) {
            setLoginInProgress(false);
            setError(e.message || '启动登录失败');
        }
    }, []);

    const handleLogout = useCallback(async () => {
        await Logout();
        setSession(null);
        setError('');
    }, []);

    const handleCancelLogin = useCallback(async () => {
        await CancelLogin();
        setLoginInProgress(false);
    }, []);

    function renderPage() {
        switch (page) {
            case 'dashboard':
                return <Dashboard session={session} loading={loading} error={error} onRetry={init} onNavigate={p => setPage(p as Page)} onLogin={handleLogin} onCancelLogin={handleCancelLogin} loginInProgress={loginInProgress} onLogout={handleLogout} />;
            case 'chat':
                return <Chat />;
            case 'diagnostics':
                return <Diagnostics />;
            case 'logs':
                return <LogViewer logs={logs} setLogs={setLogs} />;
            case 'settings':
                return <Settings />;
            case 'accounts':
                return <AccountPool session={session} onSessionChange={init} />;
            case 'register':
                return <RegisterPage />;
            case 'monitor':
                return <MonitorPage />;
        }
    }

    return (
        <div className="app">
            <LogListener onLog={(entry) => setLogs(prev => [...prev.slice(-999), entry])} />
            <Sidebar currentPage={page} onNavigate={setPage} session={session} loading={loading} loginInProgress={loginInProgress} onLogin={handleLogin} onCancelLogin={handleCancelLogin} />
            <main className="content">
                <ErrorBoundary>
                    {renderPage()}
                </ErrorBoundary>
            </main>
        </div>
    );
}

export default App;
