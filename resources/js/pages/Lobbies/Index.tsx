import { Head, router, usePage, usePoll } from '@inertiajs/react';
import {
    type KeyboardEvent,
    type PointerEvent,
    type RefObject,
    useEffect,
    useLayoutEffect,
    useRef,
    useState,
} from 'react';

interface Member {
    id: string;
    name: string;
    profileUrl: string;
    host: boolean;
    you: boolean;
    friend: boolean;
    // character is the in-game name, known only for the match you're playing in.
    character?: string;
    // color is the player's in-game color as #RRGGBB, read from the same record.
    color?: string;
}

interface Lobby {
    id: string;
    name: string;
    hostId: string;
    code: string;
    players: number;
    maxPlayers: number;
    language: string;
    houseRules: string;
    houseRulesName: string;
    playStyle: string;
    state: string;
    joinable: boolean;
    joined: boolean;
    joinUrl: string;
    members: Member[];
}

interface RulesOption {
    value: string;
    label: string;
}

interface Props {
    lobbies: Lobby[];
    rules: string;
    rulesList: RulesOption[];
    error?: { title: string; hint: string; detail: string };
}

type Watching = Record<string, string>;

interface Preferences {
    autoRefresh: boolean;
    watching: Watching;
}

const autoRefreshKey = 'dotp.autoRefresh';
const watchingKey = 'dotp.watching';
const pollInterval = 15_000;

const columns = 'grid grid-cols-[17rem_5.75rem_7.6rem_11.2rem_1fr_7rem] items-center';

export default function Index({ lobbies, rules, rulesList, error }: Props) {
    const [openId, setOpenId] = useState<string | null>(null);
    const listRef = useRef<HTMLDivElement>(null);
    const [refreshing, setRefreshing] = useState(false);
    const [autoRefresh, setAutoRefresh] = useState(false);
    const [watching, setWatching] = useState<Watching>({});
    const [blocked, setBlocked] = useState(false);
    const { desktop, version, preferences } = usePage<{
        desktop: boolean;
        version: string;
        preferences: Preferences | null;
    }>().props;

    // The desktop app keeps these in a file; the browser in localStorage...
    useEffect(() => {
        if (preferences) {
            setAutoRefresh(preferences.autoRefresh);
            setWatching(preferences.watching);
            return;
        }
        setAutoRefresh(readStorage(autoRefreshKey, false));
        setWatching(readStorage(watchingKey, {}));
        // Only the first render's preferences: later partial reloads don't carry them...
    }, []);

    const persist = (next: Preferences) => {
        if (preferences) {
            void savePreferences(next);
            return;
        }
        writeStorage(autoRefreshKey, next.autoRefresh);
        writeStorage(watchingKey, next.watching);
    };

    const watchCount = Object.keys(watching).length;
    const polling = autoRefresh || watchCount > 0;
    // Marked on each finished refresh: Inertia keeps an unchanged lobbies prop as it was, so the data can't tell...
    const [updatedAt, setUpdatedAt] = useState(() => Date.now());
    const markUpdated = () => setUpdatedAt(Date.now());
    const { start, stop } = usePoll(
        pollInterval,
        { only: ['lobbies'], onSuccess: markUpdated },
        { autoStart: false, background: 'continue' },
    );

    useEffect(() => {
        if (polling) {
            start();
        } else {
            stop();
        }
    }, [polling, start, stop]);

    useEffect(() => {
        const opened = lobbies.filter((lobby) => lobby.joinable && watching[lobby.hostId] !== undefined);
        if (opened.length === 0) {
            return;
        }

        opened.forEach((lobby) => void notifyJoinable(lobby, desktop));

        const remaining = { ...watching };
        opened.forEach((lobby) => delete remaining[lobby.hostId]);
        setWatching(remaining);
        persist({ autoRefresh, watching: remaining });
    }, [lobbies, watching]);

    const toggleAutoRefresh = (enabled: boolean) => {
        setAutoRefresh(enabled);
        persist({ autoRefresh: enabled, watching });
    };

    const toggleWatch = async (lobby: Lobby) => {
        const next = { ...watching };

        if (next[lobby.hostId] !== undefined) {
            delete next[lobby.hostId];
        } else {
            if (!desktop && !(await notificationsAllowed())) {
                setBlocked(true);
                return;
            }
            next[lobby.hostId] = lobby.name;
        }

        setBlocked(false);
        setWatching(next);
        persist({ autoRefresh, watching: next });
    };

    const current = Math.max(
        0,
        rulesList.findIndex((option) => option.value === rules),
    );

    const visit = (nextRules: string) => {
        router.get('/', nextRules ? { rules: nextRules } : {}, {
            preserveState: true,
            preserveScroll: true,
            onStart: () => setRefreshing(true),
            onSuccess: markUpdated,
            onFinish: () => setRefreshing(false),
        });
    };

    const cycle = (step: number) => {
        const next = (current + step + rulesList.length) % rulesList.length;
        visit(rulesList[next].value);
    };

    return (
        <>
            <Head title="Dawson Oaks Lobbies" />

            <div className="backdrop relative flex min-h-screen flex-col items-center justify-center gap-10 overflow-x-auto px-4 pt-10 pb-16 font-game text-ink">
                <header className="flex w-[70rem] shrink-0 items-center justify-between gap-8 pr-2 pl-3">
                    <h1 className="title-badge -rotate-[4deg] px-6 pt-3 pb-4 text-center font-title text-[3.4rem] leading-[0.9] text-cream uppercase [text-shadow:0_0.3rem_0_#2f1d17]">
                        Dawson Oaks
                        <br />
                        Lobbies
                    </h1>

                    <LobbyStats lobbies={lobbies} updatedAt={updatedAt} />
                </header>

                <main className="parchment relative w-[70rem] shrink-0 rounded-[7px] px-6 pt-8 pb-5">
                    <div className={`${columns} px-4 pb-2 text-[1.35rem] text-ink-soft`}>
                        <span>Lobby Name</span>
                        <span>Players</span>
                        <span>Language</span>
                        <span>House Rules</span>
                        <span>Play Style</span>
                        <span />
                    </div>

                    <div className="flex gap-2">
                        <div
                            ref={listRef}
                            id="lobby-list"
                            className="list-well h-[47.5rem] flex-1 overflow-y-auto rounded-[8px] px-0.5 [scrollbar-width:none]"
                        >
                            {error && (
                                <div className="flex h-full flex-col items-center justify-center gap-2 px-8 text-center">
                                    <p className="text-[2.6rem] text-ink">{error.title}</p>
                                    <p className="font-sans text-[1.6rem] font-medium text-ink-soft">{error.hint}</p>
                                    <p className="mt-3 max-w-[48rem] font-sans text-[1.1rem] break-words text-ink-soft/70">
                                        {error.detail}
                                    </p>
                                </div>
                            )}

                            {!error && lobbies.length === 0 && (
                                <p className="px-4 py-6 text-center text-[1.8rem] text-ink-soft">No lobbies found</p>
                            )}

                            {lobbies.map((lobby) => (
                                <LobbyRow
                                    key={lobby.id}
                                    lobby={lobby}
                                    open={openId === lobby.id}
                                    watched={watching[lobby.hostId] !== undefined}
                                    blocked={blocked}
                                    onToggle={() => setOpenId(openId === lobby.id ? null : lobby.id)}
                                    onWatch={() => void toggleWatch(lobby)}
                                />
                            ))}
                        </div>
                        <GameScrollbar target={listRef} />
                    </div>

                    <div className="mt-6 grid grid-cols-[1fr_auto_1fr] items-center gap-4">
                        <div className="flex min-w-0 flex-col items-start gap-1">
                            <GameCheckbox
                                label="Auto Refresh"
                                title={`Refresh every ${pollInterval / 1000} seconds`}
                                checked={polling}
                                locked={watchCount > 0}
                                onChange={toggleAutoRefresh}
                            />
                            {watchCount > 0 && (
                                <span className="max-w-full truncate font-sans text-[1.2rem] font-semibold text-ink-soft">
                                    Watching {Object.values(watching).join(', ')}
                                </span>
                            )}
                        </div>

                        <div className="flex items-center gap-1.5">
                            <ArrowButton label="Previous house rules" direction="left" onClick={() => cycle(-1)} />
                            <span className="min-w-[12.25rem] rounded-[5px] bg-[#3d3027]/20 px-2.5 py-1.5 text-center text-[1.65rem] uppercase text-ink">
                                {rulesList[current]?.label}
                            </span>
                            <ArrowButton label="Next house rules" direction="right" onClick={() => cycle(1)} />
                        </div>

                        <div className="flex justify-end">
                            <GameButton onClick={() => visit(rules)} disabled={refreshing}>
                                {refreshing ? 'Loading' : 'Refresh'}
                            </GameButton>
                        </div>
                    </div>
                </main>

                <footer className="absolute inset-x-0 bottom-4 flex flex-wrap justify-center gap-x-3 px-4 text-center font-sans text-[1.2rem] text-cream/60 [text-shadow:0_1px_3px_rgba(0,0,0,0.8)]">
                    {version && <UpdateCheck version={version} />}
                    <span>
                        Unofficial fan-made tool. Not affiliated with or endorsed by Striped Panda or Dawson Oaks
                        Trailer Park.
                    </span>
                </footer>
            </div>
        </>
    );
}

function LobbyRow({
    lobby,
    open,
    watched,
    blocked,
    onToggle,
    onWatch,
}: {
    lobby: Lobby;
    open: boolean;
    watched: boolean;
    blocked: boolean;
    onToggle: () => void;
    onWatch: () => void;
}) {
    const onKeyDown = (event: KeyboardEvent<HTMLDivElement>) => {
        if (event.target === event.currentTarget && (event.key === 'Enter' || event.key === ' ')) {
            event.preventDefault();
            onToggle();
        }
    };

    return (
        <div className="mx-1 border-b-2 border-[#8c6c5f]">
            <div
                role="button"
                tabIndex={0}
                onClick={onToggle}
                onKeyDown={onKeyDown}
                aria-expanded={open}
                className={`${columns} h-[4.3rem] w-full cursor-pointer px-2.5 text-left text-[2.05rem] leading-[1.15] transition-[background-color,box-shadow] hover:bg-[#c9a57c]/45 hover:shadow-[inset_4px_0_0_var(--color-button)] focus-visible:bg-[#c9a57c]/45 focus-visible:outline-none ${open ? 'bg-[#c9a57c]/45 shadow-[inset_4px_0_0_var(--color-button)]' : ''}`}
            >
                <span className="flex min-w-0 items-center gap-2 pr-2">
                    <FitName name={lobby.name} />
                    <FriendCount count={lobby.members.filter((member) => member.friend).length} />
                </span>
                <span>
                    {lobby.players}/{lobby.maxPlayers}
                </span>
                <span>{lobby.language}</span>
                <span>{lobby.houseRulesName}</span>
                <span>{lobby.playStyle}</span>
                <span className="flex items-center justify-end gap-2 whitespace-nowrap">
                    {watched && <BellIcon className="h-[1.7rem] w-[1.7rem] shrink-0 fill-ink-soft" />}
                    {lobby.joined ? (
                        <span
                            title="Your Steam account is in this lobby"
                            className="inline-flex h-[3.3rem] items-center justify-center rounded-[6px] px-3 text-[1.9rem] text-ink ring-2 ring-button"
                        >
                            You&rsquo;re In
                        </span>
                    ) : lobby.joinable ? (
                        <a
                            href={lobby.joinUrl}
                            onClick={(event) => event.stopPropagation()}
                            className="inline-flex h-[3.3rem] w-[7.6rem] items-center justify-center rounded-[6px] bg-button text-[2.05rem] text-cream ring-1 ring-[#3e2a23]/60 transition hover:brightness-115 active:brightness-95"
                        >
                            Join
                        </a>
                    ) : (
                        lobby.state
                    )}
                </span>
            </div>

            {open && <MemberPanel lobby={lobby} watched={watched} blocked={blocked} onWatch={onWatch} />}
        </div>
    );
}

type UpdateState = 'idle' | 'checking' | 'up-to-date' | 'available' | 'managed' | 'failed';

const updateLabels: Record<UpdateState, string> = {
    idle: 'Check for updates',
    checking: 'Checking…',
    'up-to-date': 'You’re up to date',
    available: 'Update available',
    managed: 'Updates come from your package manager',
    failed: 'Couldn’t check for updates',
};

function UpdateCheck({ version }: { version: string }) {
    const [state, setState] = useState<UpdateState>('idle');

    const check = async () => {
        setState('checking');
        try {
            const response = await fetch('/update-checks', {
                method: 'POST',
                headers: { Accept: 'application/json', 'X-XSRF-TOKEN': xsrfToken() },
            });
            if (!response.ok) {
                setState('failed');
                return;
            }
            const result = (await response.json()) as { status: UpdateState };
            setState(result.status);
        } catch {
            setState('failed');
        }
    };

    return (
        <span>
            v{version} ·{' '}
            <button
                type="button"
                onClick={() => void check()}
                disabled={state === 'checking'}
                className="underline decoration-cream/30 underline-offset-2 hover:text-cream hover:decoration-cream/70 disabled:no-underline"
            >
                {updateLabels[state]}
            </button>
        </span>
    );
}

function LobbyStats({ lobbies, updatedAt }: { lobbies: Lobby[]; updatedAt: number }) {
    const [now, setNow] = useState(() => Date.now());

    useEffect(() => {
        const timer = window.setInterval(() => setNow(Date.now()), 1000);
        return () => window.clearInterval(timer);
    }, []);

    const players = lobbies.reduce((total, lobby) => total + lobby.players, 0);
    const seconds = Math.max(0, Math.round((now - updatedAt) / 1000));
    const updated =
        seconds < 60 ? `${seconds}s` : `${Math.floor(seconds / 60)}m ${String(seconds % 60).padStart(2, '0')}s`;

    return (
        <div className="flex flex-col items-center gap-1.5 text-cream [text-shadow:0_2px_0_rgba(40,22,14,0.8),0_2px_10px_rgba(0,0,0,0.6)]">
            <dl className="flex items-stretch">
                <Stat value={String(lobbies.length)} label={lobbies.length === 1 ? 'Lobby' : 'Lobbies'} />
                <Stat value={String(players)} label={players === 1 ? 'Player' : 'Players'} />
            </dl>
            <span className="font-sans text-[1.15rem] font-medium text-cream/50 tabular-nums [text-shadow:0_1px_3px_rgba(0,0,0,0.7)]">
                Updated {updated} ago
            </span>
        </div>
    );
}

function Stat({ value, label }: { value: string; label: string }) {
    return (
        <div className="flex min-w-[7.5rem] flex-col items-center border-l border-cream/25 px-5 first:border-l-0">
            <dd className="font-game text-[3.4rem] leading-none">{value}</dd>
            <dt className="mt-1 font-game text-[1.25rem] tracking-[0.08em] text-cream/70 uppercase">{label}</dt>
        </div>
    );
}

function memberRole(member: Member): string {
    if (member.host && member.you) {
        return 'Host · You';
    }
    if (member.host) {
        return member.friend ? 'Host · Friend' : 'Host';
    }
    if (member.you) {
        return 'You';
    }

    return member.friend ? 'Friend' : '';
}

function FriendCount({ count }: { count: number }) {
    if (count === 0) {
        return null;
    }

    const label = `${count} of your friends ${count === 1 ? 'is' : 'are'} in this lobby`;

    return (
        <span
            title={label}
            aria-label={label}
            className="inline-flex h-[2.3rem] shrink-0 items-center gap-1 rounded-full bg-button px-2.5 font-sans text-[1.35rem] font-semibold text-cream"
        >
            <PersonIcon className="h-[1.35rem] w-[1.35rem] fill-cream" />
            {count}
        </span>
    );
}

// TextMeshPro auto-size: keep the full size and only shrink when the name overflows its column...
function FitName({ name }: { name: string }) {
    const ref = useRef<HTMLSpanElement>(null);

    useLayoutEffect(() => {
        const fit = () => {
            const element = ref.current;
            if (!element) {
                return;
            }

            element.style.fontSize = '';
            let size = parseFloat(getComputedStyle(element).fontSize);
            const smallest = size * 0.5;
            while (element.scrollWidth > element.clientWidth && size > smallest) {
                size -= 0.5;
                element.style.fontSize = `${size}px`;
            }
        };

        fit();
        void document.fonts.ready.then(fit);

        // The cell's width settles after fonts and siblings (the friend pill) lay out...
        const cell = ref.current?.parentElement;
        if (!cell) {
            return;
        }
        let width = cell.clientWidth;
        const observer = new ResizeObserver(() => {
            if (cell.clientWidth !== width) {
                width = cell.clientWidth;
                fit();
            }
        });
        observer.observe(cell);
        return () => observer.disconnect();
    }, [name]);

    return (
        <span ref={ref} className="min-w-0 overflow-hidden text-ellipsis whitespace-nowrap">
            {name}
        </span>
    );
}

// OUTLINE draws the dark edge the game puts around colored player names. It's
// in em so it scales with the text like the game's, and uses 16 text shadows
// around a circle; -webkit-text-stroke would eat into the letters instead.
const OUTLINE = Array.from({ length: 16 }, (_, i) => {
    const angle = (i / 16) * 2 * Math.PI;
    const x = (Math.cos(angle) * 0.075).toFixed(3);
    const y = (Math.sin(angle) * 0.075).toFixed(3);

    return `${x}em ${y}em 0 #1b1210`;
}).join(', ');

// GameScrollbar stands in for the list's hidden native scrollbar, drawn the
// way the game draws its own: a dark thumb on a faint track, with the
// ordinary pointer rather than a grab cursor.
function GameScrollbar({ target }: { target: RefObject<HTMLDivElement | null> }) {
    const track = useRef<HTMLDivElement>(null);
    const drag = useRef<{ startY: number; startScroll: number } | null>(null);
    const [thumb, setThumb] = useState({ top: 0, height: 1, scrollable: false });

    useEffect(() => {
        const list = target.current;
        if (!list) return;

        const measure = () => {
            const { scrollTop, scrollHeight, clientHeight } = list;
            const scrollable = scrollHeight > clientHeight + 1;
            const height = scrollable ? Math.max(clientHeight / scrollHeight, 0.08) : 1;
            const top = scrollable ? (scrollTop / (scrollHeight - clientHeight)) * (1 - height) : 0;
            setThumb({ top, height, scrollable });
        };

        // Rows open and close and the list refreshes, so watch the content's size, not just the list's.
        const resize = new ResizeObserver(measure);
        const watchChildren = () => {
            resize.disconnect();
            resize.observe(list);
            for (const child of Array.from(list.children)) resize.observe(child);
            measure();
        };
        const mutations = new MutationObserver(watchChildren);
        mutations.observe(list, { childList: true });
        list.addEventListener('scroll', measure, { passive: true });
        watchChildren();

        return () => {
            list.removeEventListener('scroll', measure);
            mutations.disconnect();
            resize.disconnect();
        };
    }, [target]);

    const scrollPerPixel = () => {
        const list = target.current;
        const height = track.current?.clientHeight ?? 0;
        if (!list || height === 0) return 0;

        return (list.scrollHeight - list.clientHeight) / (height * (1 - thumb.height));
    };

    const startDrag = (event: PointerEvent<HTMLDivElement>) => {
        if (!thumb.scrollable || !target.current) return;
        event.preventDefault();
        event.stopPropagation();
        event.currentTarget.setPointerCapture(event.pointerId);
        drag.current = { startY: event.clientY, startScroll: target.current.scrollTop };
    };

    const moveDrag = (event: PointerEvent<HTMLDivElement>) => {
        if (!drag.current || !target.current) return;
        target.current.scrollTop = drag.current.startScroll + (event.clientY - drag.current.startY) * scrollPerPixel();
    };

    const endDrag = () => {
        drag.current = null;
    };

    const page = (event: PointerEvent<HTMLDivElement>) => {
        const list = target.current;
        const bounds = track.current?.getBoundingClientRect();
        if (!list || !bounds || !thumb.scrollable) return;

        const thumbTop = bounds.top + thumb.top * bounds.height;
        const direction = event.clientY < thumbTop ? -1 : 1;
        list.scrollBy({ top: direction * list.clientHeight * 0.9, behavior: 'smooth' });
    };

    return (
        <div
            ref={track}
            role="scrollbar"
            aria-controls="lobby-list"
            aria-orientation="vertical"
            aria-valuenow={Math.round((thumb.top / Math.max(1 - thumb.height, 0.0001)) * 100)}
            className="relative mt-3 h-[45rem] w-[1.13rem] rounded-[0.2rem] bg-button/20"
            onPointerDown={page}
            onWheel={(event) => target.current?.scrollBy({ top: event.deltaY })}
        >
            <div
                className={`absolute inset-x-0 rounded-[0.2rem] bg-button ${thumb.scrollable ? 'hover:bg-[#6d4a3a]' : ''}`}
                style={{ top: `${thumb.top * 100}%`, height: `${thumb.height * 100}%` }}
                onPointerDown={startDrag}
                onPointerMove={moveDrag}
                onPointerUp={endDrag}
                onPointerCancel={endDrag}
            />
        </div>
    );
}

function MemberPanel({
    lobby,
    watched,
    blocked,
    onWatch,
}: {
    lobby: Lobby;
    watched: boolean;
    blocked: boolean;
    onWatch: () => void;
}) {
    const hidden = Math.max(0, lobby.players - lobby.members.length);
    const canWatch = !lobby.joinable && !lobby.joined;

    return (
        <div className="border-t border-[#8c6c5f]/40 bg-[#d9bd98]/20 px-5 pt-2 pb-3">
            <div className="mb-1.5 flex items-baseline justify-between text-[1.35rem] text-ink-soft">
                <h3>
                    Players {lobby.players}/{lobby.maxPlayers}
                </h3>
                <span className="flex items-center gap-1.5">
                    Code <span className="text-ink">{lobby.code || '-'}</span>
                    {lobby.code && <CopyButton text={lobby.code} label="Copy lobby code" />}
                </span>
            </div>

            <ul className="flex flex-col">
                {lobby.members.map((member) => (
                    <li
                        key={member.id}
                        className="flex items-center justify-between border-b border-[#8c6c5f]/35 py-1.5 last:border-b-0"
                    >
                        <span className="flex min-w-0 items-center gap-2">
                            <a
                                href={member.profileUrl}
                                target="_blank"
                                rel="noreferrer"
                                className={`truncate text-[1.6rem] uppercase ${member.color ? '-mx-[0.12em] px-[0.12em] hover:brightness-110' : 'hover:text-[#7a4a32]'}`}
                                style={member.color ? { color: member.color, textShadow: OUTLINE } : undefined}
                            >
                                {member.name || member.id}
                            </a>
                            {member.character &&
                                member.character.trim().toLowerCase() !== member.name.toLowerCase() && (
                                    <span className="truncate text-[1.35rem] text-ink-soft/80">
                                        {member.character.trim()}
                                    </span>
                                )}
                            {member.friend && (
                                <span title="Your Steam friend" aria-label="Your Steam friend" className="shrink-0">
                                    <PersonIcon className="h-[1.6rem] w-[1.6rem] -translate-y-[0.18rem] fill-button" />
                                </span>
                            )}
                        </span>
                        <span className="text-[1.35rem] text-ink-soft">{memberRole(member)}</span>
                    </li>
                ))}
            </ul>

            {(hidden > 0 || canWatch) && (
                <div className="mt-2 flex min-h-[3.4rem] items-center justify-between gap-4 border-t border-[#8c6c5f]/35 pt-2">
                    <span className="text-[1.2rem] text-ink-soft">
                        {hidden > 0 &&
                            `+ ${hidden} ${hidden === 1 ? 'player' : 'players'} hidden by Steam until you join`}
                    </span>

                    {canWatch && (
                        <div className="flex shrink-0 items-center gap-3">
                            <span className="text-right text-[1.2rem] text-ink-soft">
                                {blocked
                                    ? 'Notifications are blocked for this site'
                                    : watched
                                      ? 'Click to stop watching'
                                      : 'Get notified when this host has a joinable lobby'}
                            </span>
                            <button
                                type="button"
                                onClick={onWatch}
                                className="inline-flex h-[3.4rem] items-center gap-2 rounded-[6px] bg-button px-3.5 text-[1.45rem] uppercase text-cream ring-1 ring-[#3e2a23]/60 transition hover:brightness-115"
                            >
                                <BellIcon className="h-[1.4rem] w-[1.4rem] fill-cream" />
                                {watched ? 'Watching' : 'Notify Me'}
                            </button>
                        </div>
                    )}
                </div>
            )}
        </div>
    );
}

const buttonStyle =
    'inline-flex h-[4.75rem] w-[12.4rem] items-center justify-center rounded-[6px] bg-button-glass text-[2.6rem] uppercase text-cream ring-1 ring-[#3e2a23]/60 transition hover:brightness-115 active:brightness-95 disabled:opacity-70';

function GameButton({ children, onClick, disabled }: { children: string; onClick: () => void; disabled?: boolean }) {
    return (
        <button type="button" onClick={onClick} disabled={disabled} className={buttonStyle}>
            {children}
        </button>
    );
}

function ArrowButton({
    label,
    direction,
    onClick,
}: {
    label: string;
    direction: 'left' | 'right';
    onClick: () => void;
}) {
    return (
        <button
            type="button"
            aria-label={label}
            onClick={onClick}
            className="flex h-[3.1rem] w-[4.1rem] items-center justify-center rounded-[6px] bg-button-glass ring-1 ring-[#3e2a23]/60 transition hover:brightness-115"
        >
            <svg
                viewBox="0 0 10 12"
                className={`h-[0.95rem] w-[0.95rem] fill-cream ${direction === 'left' ? 'rotate-180' : ''}`}
            >
                <path d="M0 0 L10 6 L0 12 Z" />
            </svg>
        </button>
    );
}

function GameCheckbox({
    label,
    title,
    checked,
    locked,
    onChange,
}: {
    label: string;
    title: string;
    checked: boolean;
    locked: boolean;
    onChange: (checked: boolean) => void;
}) {
    return (
        <label
            title={locked ? 'Stays on while you are watching a lobby' : title}
            className={`flex items-center gap-2 text-[1.65rem] uppercase text-ink ${locked ? 'cursor-default opacity-75' : 'cursor-pointer'}`}
        >
            <input
                type="checkbox"
                className="peer sr-only"
                checked={checked}
                disabled={locked}
                onChange={(event) => onChange(event.target.checked)}
            />
            <span className="flex h-[3.1rem] w-[3.1rem] items-center justify-center rounded-[6px] bg-button-glass ring-1 ring-[#3e2a23]/60 transition peer-hover:brightness-115 peer-focus-visible:outline-2 peer-focus-visible:outline-offset-2 peer-focus-visible:outline-ink">
                {checked && (
                    <svg viewBox="0 0 12 10" className="h-[1.3rem] w-[1.3rem] fill-none stroke-cream stroke-[2.2]">
                        <path d="M1 5.2 L4.4 8.5 L11 1.5" />
                    </svg>
                )}
            </span>
            {label}
        </label>
    );
}

function CopyButton({ text, label }: { text: string; label: string }) {
    const [copied, setCopied] = useState(false);

    useEffect(() => {
        if (!copied) {
            return;
        }
        const timer = window.setTimeout(() => setCopied(false), 1500);
        return () => window.clearTimeout(timer);
    }, [copied]);

    const copy = async () => {
        if (await copyText(text)) {
            setCopied(true);
        }
    };

    return (
        <button
            type="button"
            title={copied ? 'Copied' : label}
            aria-label={copied ? 'Copied' : label}
            onClick={() => void copy()}
            className="inline-flex h-[1.9rem] w-[1.9rem] items-center justify-center rounded-[4px] text-ink-soft transition hover:bg-ink/10 hover:text-ink"
        >
            {copied ? (
                <svg
                    viewBox="0 0 12 10"
                    className="h-[1.1rem] w-[1.1rem] fill-none stroke-current stroke-[2.2]"
                    aria-hidden
                >
                    <path d="M1 5.2 L4.4 8.5 L11 1.5" />
                </svg>
            ) : (
                <svg viewBox="0 0 16 16" className="h-[1.3rem] w-[1.3rem] fill-current" aria-hidden>
                    <path
                        d="M5.5 1h6A2.5 2.5 0 0 1 14 3.5v6a2.5 2.5 0 0 1-2.5 2.5H11V9.5V4.5A1.5 1.5 0 0 0 9.5 3H4.5v-.5A1.5 1.5 0 0 1 5.5 1Z"
                        opacity="0.55"
                    />
                    <path d="M3.5 4h5A1.5 1.5 0 0 1 10 5.5v8A1.5 1.5 0 0 1 8.5 15h-5A1.5 1.5 0 0 1 2 13.5v-8A1.5 1.5 0 0 1 3.5 4Z" />
                </svg>
            )}
        </button>
    );
}

// The async Clipboard API needs a focused, secure page; the hidden-textarea
// fallback covers webviews that don't grant it...
async function copyText(text: string): Promise<boolean> {
    try {
        await navigator.clipboard.writeText(text);
        return true;
    } catch {
        const area = document.createElement('textarea');
        area.value = text;
        area.style.position = 'fixed';
        area.style.opacity = '0';
        document.body.appendChild(area);
        area.select();
        const ok = document.execCommand('copy');
        area.remove();
        return ok;
    }
}

function PersonIcon({ className }: { className: string }) {
    return (
        <svg viewBox="0 0 16 16" className={className} aria-hidden>
            <circle cx="8" cy="4.6" r="3.1" />
            <path d="M2 14.2c0-3.1 2.7-5.2 6-5.2s6 2.1 6 5.2c0 .5-.4.8-.9.8H2.9c-.5 0-.9-.3-.9-.8Z" />
        </svg>
    );
}

function BellIcon({ className }: { className: string }) {
    return (
        <svg viewBox="0 0 16 16" className={className} aria-hidden>
            <path d="M8 1.5a1 1 0 0 1 1 1v.6a4.5 4.5 0 0 1 3.5 4.4v2.8l1.3 1.6a.6.6 0 0 1-.5 1H2.7a.6.6 0 0 1-.5-1l1.3-1.6V7.5A4.5 4.5 0 0 1 7 3.1v-.6a1 1 0 0 1 1-1Zm-1.8 12.4h3.6a1.8 1.8 0 0 1-3.6 0Z" />
        </svg>
    );
}

async function notificationsAllowed(): Promise<boolean> {
    if (!('Notification' in window)) {
        return false;
    }

    if (Notification.permission === 'default') {
        await Notification.requestPermission();
    }

    return Notification.permission === 'granted';
}

async function notifyJoinable(lobby: Lobby, desktop: boolean) {
    const title = `${lobby.name}'s lobby is joinable`;
    const body = `${lobby.players}/${lobby.maxPlayers} players · ${lobby.houseRulesName} · ${lobby.playStyle}\nClick to join in Steam.`;
    const id = `dotp-${lobby.hostId}`;

    if (desktop) {
        await fetch('/notifications', {
            method: 'POST',
            headers: {
                'Content-Type': 'application/json',
                Accept: 'application/json',
                'X-XSRF-TOKEN': xsrfToken(),
            },
            body: JSON.stringify({ id, title, body, url: lobby.joinUrl }),
        });
        return;
    }

    if (!('Notification' in window) || Notification.permission !== 'granted') {
        return;
    }

    const notification = new Notification(title, { body, tag: id, requireInteraction: true });

    notification.onclick = () => {
        window.focus();
        window.location.href = lobby.joinUrl;
        notification.close();
    };
}

async function savePreferences(preferences: Preferences) {
    await fetch('/preferences', {
        method: 'PUT',
        headers: {
            'Content-Type': 'application/json',
            Accept: 'application/json',
            'X-XSRF-TOKEN': xsrfToken(),
        },
        body: JSON.stringify(preferences),
    });
}

function xsrfToken(): string {
    const cookie = document.cookie.split('; ').find((part) => part.startsWith('XSRF-TOKEN='));
    return cookie ? decodeURIComponent(cookie.slice('XSRF-TOKEN='.length)) : '';
}

function readStorage<T>(key: string, fallback: T): T {
    try {
        const value = window.localStorage.getItem(key);
        return value === null ? fallback : (JSON.parse(value) as T);
    } catch {
        return fallback;
    }
}

function writeStorage(key: string, value: unknown) {
    try {
        window.localStorage.setItem(key, JSON.stringify(value));
    } catch {
        // Private windows can refuse storage; the setting just won't persist...
    }
}
