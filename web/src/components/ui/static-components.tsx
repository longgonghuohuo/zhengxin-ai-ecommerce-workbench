import React from 'react'
import { cn } from '@/lib/utils'

// 静态标题组件
export const StaticH1 = ({ children, className, ...props }: any) => {
  const filteredProps = filterDOMProps(props)
  return (
    <h1 className={cn('text-3xl font-bold tracking-tight', className)} {...filteredProps}>
      {children}
    </h1>
  )
}

export const StaticH2 = ({ children, className, ...props }: any) => {
  const filteredProps = filterDOMProps(props)
  return (
    <h2 className={cn('text-2xl font-semibold tracking-tight', className)} {...filteredProps}>
      {children}
    </h2>
  )
}

export const StaticH3 = ({ children, className, ...props }: any) => {
  const filteredProps = filterDOMProps(props)
  return (
    <h3 className={cn('text-xl font-semibold tracking-tight', className)} {...filteredProps}>
      {children}
    </h3>
  )
}

// 静态引用块组件
export const StaticBlockquote = ({ children, className, ...props }: any) => {
  const filteredProps = filterDOMProps(props)
  return (
    <blockquote
      className={cn('border-l-4 border-border pl-4 italic text-muted-foreground', className)}
      {...filteredProps}
    >
      {children}
    </blockquote>
  )
}

// 静态图片组件
export const StaticImage = ({
  src,
  url,
  alt,
  className,
  children,
  width,
  height,
  ...props
}: any) => {
  // img标签是void元素，不能有children，忽略children属性
  // Plate使用url属性，但HTML img使用src属性
  const { dangerouslySetInnerHTML, ...restProps } = props
  const imgSrc = src || url // 支持两种属性名称

  return (
    <img
      src={imgSrc}
      alt={alt || ''}
      width={width}
      height={height}
      className={cn('max-w-full h-auto rounded-md', className)}
      {...restProps}
    />
  )
}

// 过滤非DOM属性的函数
const filterDOMProps = (props: any) => {
  const { setOption, setOptions, getOption, getOptions, editor, element, plugin, ...domProps } =
    props
  return domProps
}

// 静态段落组件
export const StaticParagraph = ({ children, className, ...props }: any) => {
  const filteredProps = filterDOMProps(props)
  return (
    <p className={cn('leading-7 [&:not(:first-child)]:mt-6', className)} {...filteredProps}>
      {children}
    </p>
  )
}

// 静态链接组件
export const StaticLink = ({ children, href, className, ...props }: any) => (
  <a
    href={href}
    className={cn('font-medium text-primary underline underline-offset-4', className)}
    {...props}
  >
    {children}
  </a>
)

// 静态强调组件
export const StaticBold = ({ children, className, ...props }: any) => (
  <strong className={cn('font-semibold', className)} {...props}>
    {children}
  </strong>
)

export const StaticItalic = ({ children, className, ...props }: any) => (
  <em className={cn('italic', className)} {...props}>
    {children}
  </em>
)

export const StaticUnderline = ({ children, className, ...props }: any) => (
  <u className={cn('underline', className)} {...props}>
    {children}
  </u>
)

export const StaticStrikethrough = ({ children, className, ...props }: any) => (
  <s className={cn('line-through', className)} {...props}>
    {children}
  </s>
)

export const StaticCode = ({ children, className, ...props }: any) => (
  <code
    className={cn(
      'relative rounded bg-muted px-[0.3rem] py-[0.2rem] font-mono text-sm font-semibold',
      className
    )}
    {...props}
  >
    {children}
  </code>
)

// 静态组件集合
export const staticComponents = {
  h1: StaticH1,
  h2: StaticH2,
  h3: StaticH3,
  p: StaticParagraph,
  blockquote: StaticBlockquote,
  img: StaticImage,
  a: StaticLink,
  strong: StaticBold,
  em: StaticItalic,
  u: StaticUnderline,
  s: StaticStrikethrough,
  code: StaticCode,
}
