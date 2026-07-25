import { useState, useEffect } from 'react';
import { RefreshSession } from '../wailsjs/go/main/App';
import { main } from '../wailsjs/go/models';
import { LogListener } from './components/LogListener';
import Sidebar from './components/Sidebar';
import Dashboard from './components/Dashboard';
import Chat from './components/Chat';
import Diagnostics from './components/Diagnostics';
import LogViewer from './components/LogViewer';
import Settings from './components/Settings';
import './App.css';

export type Page = 'dashboard' | 'chat' | 'diagnostics' | 'logs' | 'settings';

interface LogEntry {
    time: string;
    level: string;
    message: string;
}

function App() {
    const [page, setPage] = useState<Page>('dashboard');
    const [session, setSession] = useState<main.SessionInfo | null>(null);
    const [loading, setLoading] = useState(true);
    const [error, setError] = useState('');
    const [logs, setLogs] = useState<LogEntry[]>([]);

    useEffect(() => {
        init();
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

    function renderPage() {
        switch (page) {
            case 'dashboard':
                return <Dashboard session={session} loading={loading} error={error} onRetry={init} onNavigate={p => setPage(p as Page)} />;
            case 'chat':
                return <Chat />;
            case 'diagnostics':
                return <Diagnostics />;
            case 'logs':
                return <LogViewer logs={logs} setLogs={setLogs} />;
            case 'settings':
                return <Settings />;
        }
    }

    return (
        <div className="app">
            <LogListener onLog={(entry) => setLogs(prev => [...prev.slice(-999), entry])} />
            <Sidebar currentPage={page} onNavigate={setPage} session={session} loading={loading} />
            <main className="content">
                {renderPage()}
            </main>
        </div>
    );
}

export default App;
