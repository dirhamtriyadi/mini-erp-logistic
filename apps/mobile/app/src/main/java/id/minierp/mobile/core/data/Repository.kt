package id.minierp.mobile.core.data

import id.minierp.mobile.BuildConfig
import id.minierp.mobile.core.model.*
import id.minierp.mobile.core.network.LogisticsApi
import java.util.concurrent.TimeUnit
import okhttp3.OkHttpClient
import retrofit2.Retrofit
import retrofit2.converter.gson.GsonConverterFactory

class Repository {
    @Volatile var token: String? = null
    private val client =
        OkHttpClient.Builder()
            .callTimeout(30, TimeUnit.SECONDS)
            .addInterceptor { chain ->
                val request = chain.request().newBuilder()
                token?.let { request.header("Authorization", "Bearer $it") }
                chain.proceed(request.build())
            }
            .build()
    val api: LogisticsApi =
        Retrofit.Builder()
            .baseUrl(BuildConfig.API_BASE_URL + "/")
            .client(client)
            .addConverterFactory(GsonConverterFactory.create())
            .build()
            .create(LogisticsApi::class.java)
    private var cachedItems: List<Item>? = null
    private var itemsAt = 0L
    private var cachedVehicleTypes: List<VehicleType>? = null
    private var vehicleTypesAt = 0L

    suspend fun vehicleTypes(): List<VehicleType> {
        if (cachedVehicleTypes == null || System.currentTimeMillis() - vehicleTypesAt > 300000) {
            val types = mutableListOf<VehicleType>()
            var page = 1
            do {
                val result = api.vehicleTypes(page)
                types.addAll(result.data)
                page++
                val more = result.meta?.has_next == true
            } while (more)
            cachedVehicleTypes = types
            vehicleTypesAt = System.currentTimeMillis()
        }
        return cachedVehicleTypes.orEmpty()
    }

    suspend fun items(): List<Item> {
        if (cachedItems == null || System.currentTimeMillis() - itemsAt > 300000) {
            val items = mutableListOf<Item>()
            var page = 1
            do {
                val result = api.items(page)
                items.addAll(result.data)
                page++
                val more = result.meta?.has_next == true
            } while (more)
            cachedItems = items
            itemsAt = System.currentTimeMillis()
        }
        return cachedItems.orEmpty()
    }

    suspend fun expeditions(): List<Expedition> {
        val items = mutableListOf<Expedition>()
        var page = 1
        do {
            val result = api.expeditions(page)
            items.addAll(result.data)
            page++
            val more = result.meta?.has_next == true
        } while (more)
        return items
    }

    fun invalidateCatalog() {
        cachedItems = null
        itemsAt = 0L
        cachedVehicleTypes = null
        vehicleTypesAt = 0L
    }

    fun clear() {
        token = null
        invalidateCatalog()
    }
}
