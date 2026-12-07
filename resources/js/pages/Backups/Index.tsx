import { Form, Link, usePage, usePoll } from '@inertiajs/react';
import { useEffect } from 'react';

type BackupStatus = 'pending' | 'running' | 'completed' | 'failed';

interface Source {
    id: number;
    path: string;
}

interface Backup {
    id: number;
    status: BackupStatus;
    file_name: string | null;
    size: number | null;
    drive_file_id: string | null;
    error: string | null;
    finished_at: string | null;
    created_at: string;
}

interface Props {
    sources: Source[];
    backups: Backup[];
    driveEmail: string | null;
}

const statusLabels: Record<BackupStatus, { text: string; className: string }> = {
    pending: { text: 'Na fila', className: 'bg-zinc-100 text-zinc-700' },
    running: { text: 'Executando', className: 'bg-amber-100 text-amber-800' },
    completed: { text: 'Concluído', className: 'bg-emerald-100 text-emerald-800' },
    failed: { text: 'Falhou', className: 'bg-red-100 text-red-800' },
};

export default function Index({ sources, backups, driveEmail }: Props) {
    const { toast } = usePage().flash;
    const busy = backups.some((backup) => backup.status === 'pending' || backup.status === 'running');

    const { start, stop } = usePoll(3000, { only: ['backups'] }, { autoStart: false });

    useEffect(() => {
        if (busy) start();
        else stop();
    }, [busy, start, stop]);

    return (
        <div className="min-h-screen bg-zinc-50 px-4 py-10 text-zinc-900">
            <main className="mx-auto flex max-w-3xl flex-col gap-6">
                <header className="flex flex-col gap-1">
                    <h1 className="text-2xl font-semibold">Backup</h1>
                    <p className="text-sm text-zinc-500">
                        Escolha pastas ou arquivos e envie uma cópia compactada para o seu Google Drive.
                    </p>
                </header>

                {typeof toast === 'string' && (
                    <div role="status" className="rounded-lg bg-zinc-900 px-4 py-3 text-sm text-white">
                        {toast}
                    </div>
                )}

                <DriveCard email={driveEmail} />
                <SourcesCard sources={sources} />
                <HistoryCard backups={backups} canRun={driveEmail !== null && sources.length > 0} busy={busy} />
            </main>
        </div>
    );
}

function Card({ title, children }: { title: string; children: React.ReactNode }) {
    return (
        <section className="flex flex-col gap-4 rounded-xl border border-zinc-200 bg-white p-5 shadow-sm">
            <h2 className="font-medium">{title}</h2>
            {children}
        </section>
    );
}

function DriveCard({ email }: { email: string | null }) {
    if (email === null) {
        return (
            <Card title="1. Google Drive">
                <p className="text-sm text-zinc-500">Conecte a conta onde os backups serão salvos.</p>
                <Link
                    href="/auth/google/redirect"
                    className="self-start rounded-lg bg-zinc-900 px-4 py-2 text-sm font-medium text-white hover:bg-zinc-700"
                >
                    Conectar Google Drive
                </Link>
            </Card>
        );
    }

    return (
        <Card title="1. Google Drive">
            <div className="flex flex-wrap items-center justify-between gap-3">
                <p className="text-sm">
                    Conectado como <strong>{email}</strong>. Os arquivos vão para a pasta <strong>Backup</strong>.
                </p>
                <Form action="/drive-account" method="delete">
                    {({ processing }) => (
                        <button
                            type="submit"
                            disabled={processing}
                            className="text-sm text-zinc-500 underline underline-offset-4 hover:text-zinc-900"
                        >
                            Desconectar
                        </button>
                    )}
                </Form>
            </div>
        </Card>
    );
}

function SourcesCard({ sources }: { sources: Source[] }) {
    return (
        <Card title="2. Caminhos">
            <Form action="/sources" method="post" resetOnSuccess className="flex flex-col gap-2">
                {({ errors, processing }) => (
                    <>
                        <div className="flex gap-2">
                            <input
                                type="text"
                                name="path"
                                placeholder="/home/usuario/Documentos"
                                className="min-w-0 grow rounded-lg border border-zinc-300 px-3 py-2 font-mono text-sm focus:border-zinc-900 focus:outline-none"
                            />
                            <button
                                type="submit"
                                disabled={processing}
                                className="rounded-lg bg-zinc-900 px-4 py-2 text-sm font-medium text-white hover:bg-zinc-700 disabled:opacity-50"
                            >
                                Adicionar
                            </button>
                        </div>
                        {errors.path && <p className="text-sm text-red-600">{errors.path}</p>}
                    </>
                )}
            </Form>

            {sources.length === 0 ? (
                <p className="text-sm text-zinc-500">Nenhum caminho adicionado ainda.</p>
            ) : (
                <ul className="divide-y divide-zinc-100 rounded-lg border border-zinc-200">
                    {sources.map((source) => (
                        <li key={source.id} className="flex items-center justify-between gap-3 px-3 py-2">
                            <span className="truncate font-mono text-sm">{source.path}</span>
                            <Form action={`/sources/${source.id}`} method="delete">
                                {({ processing }) => (
                                    <button
                                        type="submit"
                                        disabled={processing}
                                        className="text-sm text-zinc-500 hover:text-red-600"
                                    >
                                        Remover
                                    </button>
                                )}
                            </Form>
                        </li>
                    ))}
                </ul>
            )}
        </Card>
    );
}

function HistoryCard({ backups, canRun, busy }: { backups: Backup[]; canRun: boolean; busy: boolean }) {
    return (
        <Card title="3. Backups">
            <Form action="/backups" method="post">
                {({ processing }) => (
                    <button
                        type="submit"
                        disabled={!canRun || busy || processing}
                        className="rounded-lg bg-emerald-600 px-4 py-2 text-sm font-medium text-white hover:bg-emerald-500 disabled:cursor-not-allowed disabled:opacity-50"
                    >
                        {busy ? 'Backup em andamento…' : 'Fazer backup agora'}
                    </button>
                )}
            </Form>
            {!canRun && (
                <p className="text-sm text-zinc-500">Conecte o Google Drive e adicione pelo menos um caminho.</p>
            )}

            {backups.length > 0 && (
                <ul className="divide-y divide-zinc-100 rounded-lg border border-zinc-200">
                    {backups.map((backup) => (
                        <li key={backup.id} className="flex flex-col gap-1 px-3 py-2 text-sm">
                            <div className="flex flex-wrap items-center gap-2">
                                <span
                                    className={`rounded-full px-2 py-0.5 text-xs font-medium ${statusLabels[backup.status].className}`}
                                >
                                    {statusLabels[backup.status].text}
                                </span>
                                <span className="text-zinc-500">
                                    {new Date(backup.created_at).toLocaleString('pt-BR')}
                                </span>
                                {backup.size !== null && (
                                    <span className="text-zinc-500">{formatSize(backup.size)}</span>
                                )}
                                {backup.drive_file_id && (
                                    <a
                                        href={`https://drive.google.com/file/d/${backup.drive_file_id}/view`}
                                        target="_blank"
                                        rel="noreferrer"
                                        className="underline underline-offset-4"
                                    >
                                        {backup.file_name}
                                    </a>
                                )}
                            </div>
                            {backup.error && <p className="text-red-600">{backup.error}</p>}
                        </li>
                    ))}
                </ul>
            )}
        </Card>
    );
}

function formatSize(bytes: number) {
    const units = ['B', 'KB', 'MB', 'GB', 'TB'];
    let size = bytes;
    let unit = 0;
    while (size >= 1024 && unit < units.length - 1) {
        size /= 1024;
        unit++;
    }

    return `${size.toFixed(unit === 0 ? 0 : 1)} ${units[unit]}`;
}
