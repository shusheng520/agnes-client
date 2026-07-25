import { useState, useEffect, useRef } from 'react';
import { RefreshSession, ListModels, Chat } from '../wailsjs/go/main/App';
import { main } from '../wailsjs/go/models';
import './App.css';

interface Message {
    role: 'user' | 'assistant' | 'system' | 'typing';
    content: string;
}

function App() {
    const [session, setSession] = useState<main.SessionInfo | null>(null);
    const [models, setModels] = useState<main.ModelInfo[]>([]);
    const [selectedModel, setSelectedModel] = useState('agnes-2.5-flash');
    const [messages, setMessages] = useState<Message[]>([]);
    const [input, setInput] = useState('');
    const [loading, setLoading] = useState(true);
    const [error, setError] = useState('');
    const [sending, setSending] = useState(false);
    const chatRef = useRef<HTMLDivElement>(null);

    useEffect(() => {
        init();
    }, []);

    useEffect(() => {
        if (chatRef.current) {
            chatRef.current.scrollTop = chatRef.current.scrollHeight;
        }
    }, [messages]);

    async function init() {
        try {
            const s = await RefreshSession();
            setSession(s);
            const ms = await ListModels();
            setModels(ms);
            if (ms.length > 0) {
                setSelectedModel(ms[0].id);
            }
            setMessages([{ role: 'system', content: `Connected as ${s.username}.` }]);
        } catch (e: any) {
            setError(e.message || 'Failed to load session');
        } finally {
            setLoading(false);
        }
    }

    async function sendMessage() {
        if (!input.trim() || sending) return;

        const msg = input.trim();
        setInput('');
        setSending(true);
        setMessages(prev => [...prev, { role: 'user', content: msg }, { role: 'typing', content: '' }]);

        try {
            const result = await Chat(selectedModel, msg);
            setMessages(prev => {
                const next = [...prev];
                next.pop();
                next.push({ role: 'assistant', content: result });
                return next;
            });
        } catch (e: any) {
            setMessages(prev => {
                const next = [...prev];
                next.pop();
                next.push({ role: 'assistant', content: `Error: ${e.message}` });
                return next;
            });
        } finally {
            setSending(false);
        }
    }

    function handleKeyDown(e: React.KeyboardEvent) {
        if (e.key === 'Enter' && !e.shiftKey) {
            e.preventDefault();
            sendMessage();
        }
    }

    if (loading) {
        return (
            <div className="loading-screen">
                <h1>Agnes Client</h1>
                <p>Extracting credentials from AgnesCode...</p>
            </div>
        );
    }

    if (error) {
        return (
            <div className="error-screen">
                <h1>Connection Failed</h1>
                <p>{error}</p>
                <p>Make sure AgnesCode is installed and logged in.</p>
                <button onClick={() => { setLoading(true); setError(''); init(); }}>Retry</button>
            </div>
        );
    }

    return (
        <div className="app">
            <div className="status-bar">
                <div className="status-left">
                    <span className="status-dot connected" />
                    <span className="user-info">{session?.username || 'Unknown'}</span>
                </div>
                <div className="model-selector">
                    <select value={selectedModel} onChange={e => setSelectedModel(e.target.value)}>
                        {models.map(m => (
                            <option key={m.id} value={m.id}>{m.id}</option>
                        ))}
                    </select>
                </div>
            </div>

            <div className="chat-area" ref={chatRef}>
                {messages.map((msg, i) => (
                    <div key={i} className={`message ${msg.role}`}>
                        {msg.role === 'typing' ? (
                            <span className="typing-indicator" />
                        ) : msg.content}
                    </div>
                ))}
            </div>

            <div className="input-area">
                <input
                    value={input}
                    onChange={e => setInput(e.target.value)}
                    onKeyDown={handleKeyDown}
                    placeholder="Type a message..."
                    disabled={sending}
                />
                <button onClick={sendMessage} disabled={sending || !input.trim()}>
                    {sending ? '...' : 'Send'}
                </button>
            </div>
        </div>
    );
}

export default App;
