import type {ApiResponse} from "../types.ts";

const DEFAULT_BASE =  import.meta.env.VITE_API_BASE_URL ?? "http://localhost:8080"

export async function sendAllowRequest(user: string): Promise<ApiResponse> {
    const url = new URL("/api/allow", DEFAULT_BASE)
    url.searchParams.set("user", user)

    const resp = await fetch(url.toString(), {
        method: "GET",
        headers: {
            "Accept": "application/json"
        },
    });

    if (!resp.ok) {
        const txt = await resp.text()
        throw new Error(`Request failed: ${resp.status} ${txt}`)
    }

    return (await resp.json()) as ApiResponse;
}
