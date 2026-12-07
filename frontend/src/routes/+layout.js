export const ssr = false;

const defaultSite = {
	name: 'biassio.com',
	author: 'Lorenzo Biassio',
	tagline: 'Personal hub for software projects, WASM/WebGPU demos, and experiments.',
	bio: [],
	links: []
};

/** @type {import('./$types').LayoutLoad} */
export async function load({ fetch }) {
	try {
		const res = await fetch('/api/site');
		if (!res.ok) {
			return { site: defaultSite };
		}
		const site = await res.json();
		return { site };
	} catch {
		return { site: defaultSite };
	}
}
