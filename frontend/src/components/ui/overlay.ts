/** The shared look of everything that opens on top; menus, bubbles and lists use it. */
const motion = "data-[state=open]:animate-in data-[state=open]:fade-in-0 data-[state=closed]:animate-out data-[state=closed]:fade-out-0 duration-100";
export const surface = `bg-popover text-popover-foreground z-50 rounded-lg shadow-[0_0_0_1px_var(--border),0_12px_32px_-8px_rgb(0_0_0/0.45)] outline-none ${motion}`;
export const menu = `${surface} min-w-44 overflow-x-hidden overflow-y-auto p-1`;
export const menuItem = "relative flex h-7.5 cursor-default items-center gap-2.5 rounded-[5px] px-2.5 text-[13px] outline-none select-none focus:bg-accent data-[state=open]:bg-accent data-[disabled]:pointer-events-none data-[disabled]:opacity-45 data-[variant=destructive]:text-bad data-[variant=destructive]:focus:bg-bad/15 [&_svg]:pointer-events-none [&_svg]:size-4 [&_svg]:shrink-0 [&_svg:not([class*='text-'])]:text-muted-foreground data-[variant=destructive]:[&_svg]:text-bad!";
export const menuLabel = "text-muted-foreground px-2.5 pt-2 pb-1 text-xs";
export const menuSeparator = "bg-border mx-2.5 my-1 h-px";
