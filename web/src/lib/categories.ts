// Category palette + labels. Order is the CONTRACT (ARCHITECTURE §3.1):
// index = palette index = order in meta.categories.
// ["STARLINK","ONEWEB","GNSS","GEO","HEO","LEO_OTHER","MEO_OTHER"]

export interface CategoryDef {
	/** Contract id (matches meta.categories). */
	id: string;
	/** Legend label (exactly the prototype labels). */
	name: string;
	/** Hex color (prototype palette). */
	color: number;
}

export const CATEGORIES: CategoryDef[] = [
	{ id: 'STARLINK', name: 'Starlink', color: 0x3ec6ff },
	{ id: 'ONEWEB', name: 'OneWeb', color: 0xc084fc },
	{ id: 'GNSS', name: 'GNSS', color: 0xffd166 },
	{ id: 'GEO', name: 'GEO belt', color: 0xff7a90 },
	{ id: 'HEO', name: 'HEO', color: 0xff5d6b },
	{ id: 'LEO_OTHER', name: 'LEO other', color: 0xe6eefb },
	{ id: 'MEO_OTHER', name: 'MEO other', color: 0x42e6a4 }
];

/** Palette as packed rgb ints, palette-index order. */
export const PALETTE: number[] = CATEGORIES.map((c) => c.color);

/** Map a contract category id to its palette index. Unknown -> LEO_OTHER (5). */
export function categoryIndex(id: string): number {
	const i = CATEGORIES.findIndex((c) => c.id === id);
	return i >= 0 ? i : 5;
}

/** Map orbit shell id to the prototype's 0/1/2/3 (LEO/MEO/GEO/HEO). */
export function shellIndex(shell: string): number {
	switch (shell) {
		case 'LEO':
			return 0;
		case 'MEO':
			return 1;
		case 'GEO':
			return 2;
		case 'HEO':
			return 3;
		default:
			return 0;
	}
}
