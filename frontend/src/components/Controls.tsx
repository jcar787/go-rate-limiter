import {useState} from "react"
import {v4 as uuidv4} from "uuid"
import type { UserId, ApiResponse, RequestHistoryEntry } from "../types"
import { sendAllowRequest} from "../lib/api.ts"

export interface ControlsProps {
    initialUsers?: UserId[];
    onResult?: (res: ApiResponse) => void
    onHistory?: (entry: Pick<RequestHistoryEntry, "user" | "allowed" | "count">) => void
}

export default function Controls({initialUsers = ["alice", "bob"], onResult, onHistory}: ControlsProps) {
    const [users, setUsers] = useState<UserId[]>(initialUsers);
    const [selected, setSelected] = useState<UserId>(initialUsers[0] ?? "");
    const [creating, setCreating] = useState(false);
    const [burstN, setBurstN] = useState<number>(10);
    const [rps, setRps] = useState<number>(20);
    const [running, setRunning] = useState(false);

    function addFakeUsers(count: number) {
        setCreating(true)
        const next = [...users]
        for (let i = 0; i < count; i++){
            const name = `user-${uuidv4().slice(0,8)}`
            next.push(name)
        }
        setUsers(next);

        if (!selected && next.length) {
            setSelected(next[0]);
        }

        setCreating(false);
    }

    async function sendOne(user = selected) {
        if (!user) {
            return;
        }

        try {
            const res = await sendAllowRequest(user);
            onResult?.(res);
            onHistory?.({user, allowed: res.allowed, count: res.count})
        } catch(err) {
            console.error("sendOne error", err)
        }
    }

    // Burst: fire N requests at target rps. Implemented as paced sequential requests to approximate RPS
    async function burst(n = burstN, rpsTarget = rps) {
        const user = selected
        setRunning(true);
        const intervalMs = Math.max(1, Math.floor(1000 / Math.max(1, rpsTarget)));
        for (let i=0; i < n; i++){
            // send request but do not await to allow overlap, but we pace with small sleepts
            // to approximate rps, we await the request to keep order and avoid flooding the browser
            try {
                const res = await sendAllowRequest(user)
                onResult?.(res)
                onHistory?.({user, allowed: res.allowed, count: res.count})
            } catch (err) {
                console.error("burst request error", err)
            }
            // pace
            await new Promise((r) => setTimeout(r, intervalMs))
        }
        setRunning(false);
    }

    function removeUser(u: UserId) {
        setUsers((prev) => prev.filter((p) => p !== u));
        if (selected === u && users.length > 1) {
            setSelected(users[0])
        }
        if (selected === u && users.length <= 1) {
            setSelected("")
        }
    }

    return (
        <div className="w-full max-w-2xl">
            <div className="mb-4">
                <label className="block text-sm font-medium text-gray-300 mb-2">Users</label>
                <div className="flex gap-2 flex-wrap">
                    {users.map((u) => (
                        <button
                            key={u}
                            onClick={() => setSelected(u)}
                            className={`px-3 py-1 rounded-full border 
                                ${selected === u ? "bg-blue-600 text-white" : "bg-gray-700 text-gray-200"}`}
                        >
                            {u}
                        </button>
                    ))}
                    <button
                        onClick={() =>addFakeUsers(5)}
                        className="px-3 py-1 rounded-full bg-green-600 hover:bg-green-700 text-white"
                        disabled={creating}
                    >
                        +5
                    </button>
                </div>
            </div>
            <div className="mb-4">
                <label className="block text-sm font-medium text-gray-300 mb-2">Selected user</label>
                <div className="flex items-center gap-3">
                    <div className="px-3 py-2 bg-gray-800 rounded-md text-sm">{selected || "-"}</div>
                    <button
                        onClick={() => sendOne()}
                        disabled={!selected || running}
                        className="px-4 py-2 bg-blue-600 rounded-md text-white hover:bg-blue-700 disabled:opacity-60"
                        >
                        Send Request
                    </button>
                    <button
                        onClick={()=> burst(burstN, rps)}
                        disabled={!selected || running}
                        className="px-4 py-2 bg-indigo-600 rounded-md text-white hover:bg-indigo-700 disabled:opacity-60"
                    >
                        {running ? "Running..." : `Burst ${burstN}`}
                    </button>
                    <button
                        onClick={() => removeUser(selected)}
                        disabled={!selected}
                        className="px-3 py-1 bg-red-600 rounded-md text-white hover:bg-red-700 disabled:opacity-60"
                    >
                        Remove
                    </button>
                </div>
            </div>
            <div className="mb-4 grid grid-cols-2 gap-4">
                <div>
                    <label className="block text-sm font-medium text-gray-300 mb-1">Burst size</label>
                    <input
                        type="number"
                        min={1}
                        value={burstN}
                        onChange={(e) => setBurstN(Math.max(1, Number(e.target.value)))}
                        className="w-full px-3 py-2 bg-gray-800 rounded-md text-sm" />
                </div>
                <div>
                    <label className="block text-sm font-medium text-gray-300 mb-1">RPS (approx)</label>
                    <input
                        type="number"
                        min={1}
                        value={rps}
                        onChange={(e) => setRps(Math.max(1, Number(e.target.value)))}
                        className="w-full px-3 py-2 bg-gray-800 rounded-md text-sm" />

                </div>
            </div>
        </div>
    )


}
