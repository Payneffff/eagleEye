declare module 'echarts' {
  export function init(dom: HTMLElement, theme?: string, opts?: any): any
  export function getInstanceByDom(dom: HTMLElement): any
  const echarts: {
    init(dom: HTMLElement, theme?: string, opts?: any): any
    getInstanceByDom(dom: HTMLElement): any
  }
  export default echarts
}
