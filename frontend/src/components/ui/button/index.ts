import type { VariantProps } from "class-variance-authority"
import { cva } from "class-variance-authority"

export { default as Button } from "./Button.vue"

export const buttonVariants = cva(
  "btn-press inline-flex items-center justify-center gap-2 whitespace-nowrap rounded-full text-[13.5px] font-medium transition-[background-color,color,border-color,transform] duration-150 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring focus-visible:ring-offset-2 focus-visible:ring-offset-background disabled:pointer-events-none disabled:opacity-50 [&_svg]:pointer-events-none [&_svg]:size-4 [&_svg]:shrink-0",
  {
    variants: {
      variant: {
        default: "bg-primary text-primary-foreground hover:bg-primary/90",
        destructive:
          "bg-destructive text-destructive-foreground hover:bg-destructive/90",
        // Glass outline for dark mode
        outline:
          "border border-input bg-card text-foreground hover:bg-accent hover:border-ring/50",
        // Active/selected state - works in both dark and light modes
        active:
          "border border-primary/50 bg-primary text-primary-foreground light:bg-primary light:text-primary-foreground light:border-primary/50",
        secondary:
          "bg-secondary text-secondary-foreground hover:bg-accent",
        // Subtle ghost with hover
        ghost: "text-muted-foreground hover:bg-accent hover:text-foreground",
        link: "text-primary underline-offset-4 hover:underline",
        // Glass variant for cards/panels
        glass: "bg-card border border-border text-foreground hover:bg-accent",
      },
      size: {
        "default": "h-[38px] px-4 py-2",
        "xs": "h-7 rounded-full px-2",
        "sm": "h-8 rounded-full px-3 text-xs",
        "lg": "h-11 rounded-full px-8",
        "icon": "h-9 w-9",
        "icon-sm": "size-8",
        "icon-lg": "size-10",
      },
    },
    defaultVariants: {
      variant: "default",
      size: "default",
    },
  },
)

export type ButtonVariants = VariantProps<typeof buttonVariants>
