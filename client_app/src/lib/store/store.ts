import {
  combineReducers,
  configureStore,
  createListenerMiddleware,
  isAnyOf,
} from "@reduxjs/toolkit";
import { authApi } from "@/features/auth/api";
import {
  sessionEnded,
  sessionExpired,
  sessionSlice,
  tokenIssued,
} from "@/features/auth/session-slice";
import { api } from "@/lib/api/rtk-query";
import { toast } from "@/lib/toast";

const listenerMiddleware = createListenerMiddleware();

const rootReducer = combineReducers({
  session: sessionSlice.reducer,
  [api.reducerPath]: api.reducer,
});

export const makeStore = () =>
  configureStore({
    reducer: rootReducer,
    middleware: (getDefaultMiddleware) =>
      getDefaultMiddleware()
        .prepend(listenerMiddleware.middleware)
        .concat(api.middleware),
  });

export type AppStore = ReturnType<typeof makeStore>;
export type RootState = ReturnType<AppStore["getState"]>;
export type AppDispatch = AppStore["dispatch"];

export const startAppListening = listenerMiddleware.startListening.withTypes<
  RootState,
  AppDispatch
>();

const isSignInFulfilled = isAnyOf(
  authApi.endpoints.signIn.matchFulfilled,
  authApi.endpoints.signInWithMfa.matchFulfilled,
);

startAppListening({
  matcher: isSignInFulfilled,
  effect: ({ payload }, { dispatch }) => {
    if (payload.access_token) dispatch(tokenIssued(payload.access_token));
  },
});

startAppListening({
  matcher: authApi.endpoints.signOut.matchFulfilled,
  effect: (_, { dispatch }) => {
    dispatch(sessionEnded());
  },
});

startAppListening({
  matcher: isAnyOf(sessionEnded, sessionExpired),
  effect: (_, { dispatch }) => {
    dispatch(api.util.resetApiState());
  },
});

startAppListening({
  actionCreator: sessionExpired,
  effect: () => {
    toast.info({
      title: "Signed out",
      description: "Your session has ended. Sign in again.",
    });
  },
});
