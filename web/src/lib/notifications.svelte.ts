export type NotificationKind = 'success' | 'error' | 'info';

export interface Notification {
	id: number;
	kind: NotificationKind;
	message: string;
}

class NotificationCenter {
	items = $state<Notification[]>([]);
	private nextId = 1;

	push(kind: NotificationKind, message: string): number {
		const id = this.nextId++;
		this.items = [...this.items, { id, kind, message }];
		const timeout = kind === 'error' ? 6000 : 4000;
		setTimeout(() => this.dismiss(id), timeout);
		return id;
	}

	success(message: string): number {
		return this.push('success', message);
	}

	error(message: string): number {
		return this.push('error', message);
	}

	info(message: string): number {
		return this.push('info', message);
	}

	dismiss(id: number): void {
		this.items = this.items.filter((item) => item.id !== id);
	}
}

export const notifications = new NotificationCenter();
