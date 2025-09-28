import {useCallback, useState} from "react";
import Controls from "../components/Controls";
import type {RequestHistoryEntry} from "../types.ts";

export default function Dashboard() {
    const [allowedCount, setAllowedCount] = useState<number>(0);
    const [blockedCount, setBlockedCount] = useState<number>(0);
    const [history, setHistory] = useState<RequestHistoryEntry[]>([]);

    const handleResult = useCallback((res:any) => {
        console.log(res)
        if (res.allowed) {
            setAllowedCount((c) => c + 1)
        } else {
            setBlockedCount((c) => c + 1)
        }
    }, [])

    const handleHistory = useCallback((entry: Pick<RequestHistoryEntry, "user" | "count" | "allowed">) =>{
        setHistory((h) => [
            {
                id: `${Date.now()}-${Math.random().toString(36).slice(2, 8)}`,
                user: entry.user,
                allowed: entry.allowed,
                count: entry.count,
                at: Date.now(),
            },
            ...h
        ].slice(0, 200)); // cap to 200 entries
    }, [])

    return (
        <div className="min-h-screen bg-gray-900 p-8 text-white">
            <div className="max-w-6xl mx-auto grid grid-cols-1 md:grid-cols-3 gap-6">
                <div className="md:col-span-2">
                    <div className="bg-gray-800 rounded-xl p-6 shadow">
                        <h2 className="text-xl font-semibold mb-4">Controls</h2>
                        <Controls initialUsers={["alice", "bob", "charlie"]} onResult={handleResult} onHistory={handleHistory} />
                    </div>

                    <div className="mt-6 bg-gray-800 rounded-xl p-6 shadow">
                        <h2 className="text-xl font-semibold mb-4">Recent Requests</h2>
                        <div className="max-h-64 overflow-auto">
                            <table className="w-full text-sm">
                                <thead className="text-left text-gray-400">
                                    <tr>
                                        <th className="pb-2">Time</th>
                                        <th className="pb-2">User</th>
                                        <th className="pb-2">Result</th>
                                        <th className="pb-2">Count</th>
                                    </tr>
                                </thead>
                                <tbody>
                                {history.map((h) => (
                                    <tr key={h.id} className="border-t border-gray-700">
                                        <td className="py-2 text-gray-300">{new Date(h.at).toLocaleTimeString()}</td>
                                        <td className="py-2">{h.user}</td>
                                        <td className="py-2">
                                            <span className={h.allowed ? "text-green-400" : "text-red-400"}>
                                                {h.allowed ? "ALLOWED" : "BLOCKED"}
                                            </span>
                                        </td>
                                        <td className="py-2">{h.count}</td>
                                    </tr>
                                ))}
                                {history.length === 0 && (
                                    <tr>
                                        <td colSpan={4} className="py-4 text-gray-400">
                                            No requests yet - use the controls to start
                                        </td>
                                    </tr>
                                )}
                                </tbody>
                            </table>
                        </div>
                    </div>
                </div>
                <aside>
                    <div className="bg-gray-800 rounded-xl p-6 shadow mb-4">
                        <h3 className="text-lg font-semibold mb-2">Stats</h3>
                        <div className="flex flex-col gap-2">
                            <div className="flex justify-between text-gray-300">
                                <span>Allowed</span>
                                <span className="text-green-400 font-semibold">{allowedCount}</span>
                            </div>
                            <div className="flex justify-between text-gray-300">
                                <span>Blocked</span>
                                <span className="text-red-400 font-semibold">{blockedCount}</span>
                            </div>
                            <div className="flex justify-between text-gray-300">
                                <span> Total</span>
                                <span className="font-semibold">{allowedCount + blockedCount}</span>
                            </div>
                        </div>
                    </div>
                    <div className="bg-gray-800 rounded-xl p-6 shadow">
                        <h3 className="text-lg font-semibold mb-2">Quick Actions</h3>
                        <button
                            className="w-full px-4 py-2 bg-yellow-600 rounded-md hover:bg-yellow-700"
                            onClick={() => {
                                alert("Use the Controls panel to create fake users")
                            }}
                        >
                            Create fake users
                        </button>
                    </div>
                </aside>
            </div>
        </div>
    )
}
