package id.minierp.mobile.core.network

import com.google.gson.JsonObject
import id.minierp.mobile.core.model.*
import retrofit2.http.*

interface LogisticsApi {
 @PATCH("api/v1/{resource}/{id}") suspend fun editIdentity(@Path("resource") resource:String,@Path("id") id:String,@Body body:Map<String,@JvmSuppressWildcards Any>):ApiResponse<JsonObject>
 @HTTP(method="DELETE",path="api/v1/{resource}/{id}",hasBody=true) suspend fun softDelete(@Path("resource") resource:String,@Path("id") id:String,@Body body:Map<String,String>):ApiResponse<JsonObject>
 @GET("api/v1/admin/trash/{resource}") suspend fun trash(@Path("resource") resource:String,@Query("q") q:String="",@Query("page") page:Int=1):ApiResponse<List<TrashEntry>>
 @POST("api/v1/admin/trash/{resource}/{action}") suspend fun manageTrash(@Path("resource") resource:String,@Path("action") action:String,@Body body:Map<String,@JvmSuppressWildcards Any>):ApiResponse<JsonObject>

    @POST("api/v1/auth/logout") suspend fun logout(): retrofit2.Response<Unit>

    @POST("api/v1/me/password")
    suspend fun changePassword(@Body body: Map<String, String>): retrofit2.Response<Unit>

    @GET("api/v1/me") suspend fun me(): ApiResponse<Principal>

    @POST("api/v1/auth/login")
    suspend fun login(@Body body: Map<String, String>): ApiResponse<Session>

    @POST("api/v1/auth/driver/contact")
    suspend fun driverContact(@Body body: Map<String, String>): ApiResponse<Session>

    @GET("api/v1/items")
    suspend fun items(
        @Query("page") page: Int = 1,
        @Query("per_page") perPage: Int = 100,
        @Query("active") active: Boolean = true,
    ): ApiResponse<List<Item>>

    @GET("api/v1/vehicle-types")
    suspend fun vehicleTypes(
        @Query("page") page: Int = 1,
        @Query("per_page") perPage: Int = 100,
        @Query("active") active: Boolean = true,
    ): ApiResponse<List<VehicleType>>

    @PUT("api/v1/visits/{id}/vehicle-type")
    suspend fun setVehicleType(
        @Path("id") id: String,
        @Body body: Map<String, @JvmSuppressWildcards Any>,
    ): ApiResponse<Visit>

    @GET("api/v1/expeditions")
    suspend fun expeditions(
        @Query("page") page: Int = 1,
        @Query("per_page") perPage: Int = 100,
    ): ApiResponse<List<Expedition>>

    @GET("api/v1/visits")
    suspend fun visits(
        @Query("q") query: String = "",
        @Query("page") page: Int = 1,
        @Query("status") status: String? = null,
        @Query("sort_by") sortBy: String = "created_at",
        @Query("order") order: String = "desc",
    ): ApiResponse<List<Visit>>

    @GET("api/v1/visits/{id}") suspend fun visit(@Path("id") id: String): ApiResponse<Visit>

    @POST("api/v1/vehicles")
    suspend fun register(@Body body: Map<String, @JvmSuppressWildcards Any>): ApiResponse<VehicleIdentity>

    @GET("api/v1/vehicles")
    suspend fun vehicles(@Query("q") query: String = "", @Query("page") page: Int = 1): ApiResponse<List<VehicleIdentity>>

    @GET("api/v1/vehicles/{qr}")
    suspend fun vehicle(@Path("qr") qr: String): ApiResponse<VehicleLookup>

    @POST("api/v1/vehicles/{qr}/entry")
    suspend fun entry(@Path("qr") qr: String, @Body body: Map<String, @JvmSuppressWildcards Any>): ApiResponse<Visit>

    @POST("api/v1/visits/{id}/{action}")
    suspend fun action(
        @Path("id") id: String,
        @Path(value = "action", encoded = true) action: String,
        @Body body: Map<String, @JvmSuppressWildcards Any>,
    ): ApiResponse<JsonObject>

    @PATCH("api/v1/visits/{id}/loads/{load}")
    suspend fun revise(
        @Path("id") id: String,
        @Path("load") load: Long,
        @Body body: Map<String, @JvmSuppressWildcards Any>,
    ): ApiResponse<Visit>
}
