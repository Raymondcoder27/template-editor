export function debounce<T extends (...args: unknown[]) => unknown | void>(
    ms: number = 100,
    cb: T,
    immediate: boolean = false
) {
    let timeout: ReturnType<typeof setTimeout> | undefined;
    return function <U> (this: U, ...args: Parameters<typeof cb> ){
        // eslint-disable-next-line @typescript-eslint/no-this-alias
        const context = this;
        const delayed = () => {
            timeout = undefined;
            if(!immediate) cb.apply(context, args);
        }
        if(timeout) {
            clearTimeout(timeout);
        }

        timeout = setTimeout(delayed, ms);
        if(immediate) {
            cb.apply(context, args);
        }
    }
}


