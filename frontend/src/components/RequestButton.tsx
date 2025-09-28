import { useState} from "react";

interface ApiResponse {
    allowed: boolean
    count: number
    limit: number
    window: string
    resetIn: number
    algo: string
}

export default function RequestButton() {
    const [status, setStatus] = useState<"allowed" | "blocked" | null>(null)

    async function handleClick() : Promise<void> {
        try{
            const res = await fetch("http://localhost/api/allow?user=demo")
            const data: ApiResponse = await res.json()
            setStatus(data.allowed ? "allowed" : "blocked")
        } catch (error) {
            console.error("Request failed:", error)
            setStatus("blocked")
        }
    }

    return (
        <div className="flex flex-col items-center gap4">
            <button
                onClick={handleClick}
                className="px-6 py-3 bg-blue-600 text-white rounded-lg hover:bg-blue-700 transition">
                Send Request
            </button>
            {status && (
                <p className={`text-lg font-semibold ${status == "allowed" ? "text-green-500" : "text-red-500"}`}>
                    {status.toUpperCase()}
                </p>
            )}
        </div>
    )
}
