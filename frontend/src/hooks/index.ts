import { useCallback, useEffect, useRef, useState } from 'react';
import { EventsOn, EventsOff } from '../../wailsjs/runtime';

/** 订阅 Wails 事件，组件卸载时自动取消订阅。 */
export function useWailsEvent<T = any>(event: string, handler: (data: T) => void) {
    const handlerRef = useRef(handler);
    handlerRef.current = handler;

    useEffect(() => {
        EventsOn(event, (data: T) => handlerRef.current(data));
        return () => { EventsOff(event); };
    }, [event]);
}

/**
 * 复制到剪贴板，并在 resetMs 后清除“已复制”标记。
 * copied 为最近一次复制的标记值（未复制时为 null）。
 */
export function useCopyToClipboard<T>(resetMs = 2000) {
    const [copied, setCopied] = useState<T | null>(null);

    const copy = useCallback(async (text: string, marker: T) => {
        try {
            await navigator.clipboard.writeText(text);
            setCopied(marker);
            setTimeout(() => setCopied(prev => (prev === marker ? null : prev)), resetMs);
        } catch { }
    }, [resetMs]);

    return { copied, copy };
}
