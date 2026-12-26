import { sessionSlice } from "@/features/auth/session-slice";
import { useAppSelector } from "@/lib/store/hooks";
import { useGetProfileQuery } from "./api";

export function useProfile() {
  const isAuthenticated = useAppSelector(
    sessionSlice.selectors.selectIsAuthenticated,
  );
  return useGetProfileQuery(undefined, {
    skip: !isAuthenticated,
    refetchOnMountOrArgChange: true,
  });
}
