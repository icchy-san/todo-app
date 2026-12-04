import { Form, Head, router } from '@inertiajs/react';

interface Todo {
    id: number;
    title: string;
    completed: boolean;
}

interface Props {
    todos: Todo[];
}

export default function Index({ todos }: Props) {
    const remaining = todos.filter((todo) => !todo.completed).length;

    return (
        <>
            <Head title="TODO" />

            <main className="mx-auto flex min-h-screen max-w-xl flex-col gap-6 px-4 py-16 text-zinc-800">
                <h1 className="text-3xl font-bold">TODO</h1>

                <Form action="/todos" method="post" resetOnSuccess className="flex flex-col gap-1">
                    {({ errors, processing }) => (
                        <>
                            <div className="flex gap-2">
                                <input
                                    name="title"
                                    placeholder="やることを入力"
                                    className="grow rounded border border-zinc-300 px-3 py-2"
                                />
                                <button
                                    type="submit"
                                    disabled={processing}
                                    className="rounded bg-zinc-800 px-4 py-2 text-white disabled:opacity-50"
                                >
                                    追加
                                </button>
                            </div>
                            {errors.title && <p className="text-sm text-red-600">{errors.title}</p>}
                        </>
                    )}
                </Form>

                <ul className="flex flex-col divide-y divide-zinc-200 rounded border border-zinc-200">
                    {todos.map((todo) => (
                        <TodoItem key={todo.id} todo={todo} />
                    ))}
                    {todos.length === 0 && <li className="px-4 py-3 text-zinc-400">TODOはまだありません</li>}
                </ul>

                <p className="text-sm text-zinc-500">残り {remaining} 件</p>
            </main>
        </>
    );
}

function TodoItem({ todo }: { todo: Todo }) {
    const toggle = () => {
        router.patch(`/todos/${todo.id}`, { completed: !todo.completed }, { preserveScroll: true });
    };

    const destroy = () => {
        router.delete(`/todos/${todo.id}`, { preserveScroll: true });
    };

    return (
        <li className="flex items-center gap-3 px-4 py-3">
            <input type="checkbox" checked={todo.completed} onChange={toggle} className="size-4" />
            <span className={todo.completed ? 'grow text-zinc-400 line-through' : 'grow'}>{todo.title}</span>
            <button type="button" onClick={destroy} className="text-sm text-red-600 hover:underline">
                削除
            </button>
        </li>
    );
}
