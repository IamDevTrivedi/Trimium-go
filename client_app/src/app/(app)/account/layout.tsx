export default function AccountLayout({ children }: LayoutProps<"/account">) {
  return (
    <main className="flex flex-1 flex-col items-center bg-background px-6 pt-10 pb-10">
      <div className="flex w-full max-w-2xl flex-col gap-6">{children}</div>
    </main>
  );
}
